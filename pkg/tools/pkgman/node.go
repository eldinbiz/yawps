package pkgman

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"yawps/pkg/platform"
)

var nodeIDPattern = regexp.MustCompile(`(?i)^node-v(\d+\.\d+\.\d+(?:-[0-9a-z.-]+)?)-win-(x64|arm64|x86)$`)

type nodeMetaFile struct {
	LTS      string `json:"lts"`
	NPM      string `json:"npm"`
	Modules  string `json:"modules"`
	Arch     string `json:"arch"`
	Date     string `json:"date"`
	Security bool   `json:"security"`
}

type nodeContext struct {
	Enabled     bool
	CurrentLink string
	ID          string
	Version     string
	Major       int
	Arch        string
	ABI         string
	NodeExe     string
	NPMCLI      string
	NPMVersion  string
	Meta        map[string]string
}

func readNodeMetaFile(currentLink string) (*nodeMetaFile, bool) {
	raw, err := os.ReadFile(filepath.Join(currentLink, ".yawps-node.json"))
	if err != nil {
		return nil, false
	}
	var meta nodeMetaFile
	if err := json.Unmarshal(raw, &meta); err != nil {
		return nil, false
	}
	return &meta, true
}

func parseNodeID(id string) (version, arch string, major int) {
	if matches := nodeIDPattern.FindStringSubmatch(id); len(matches) > 2 {
		version = strings.ToLower(matches[1])
		arch = strings.ToLower(matches[2])
		parts := strings.SplitN(version, ".", 2)
		if len(parts) > 0 {
			_, _ = fmt.Sscanf(parts[0], "%d", &major)
		}
	}
	return version, arch, major
}

func currentNodeID(currentLink string) string {
	target, err := os.Readlink(currentLink)
	if err != nil {
		return ""
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(filepath.Dir(currentLink), target)
	}
	return filepath.Base(filepath.Clean(target))
}

func (t *Tool) nodeContext() nodeContext {
	cfg, _ := platform.LoadConfig(t.paths)
	ctx := nodeContext{
		Enabled:     cfg.EngineSettings("node").Enabled,
		CurrentLink: t.paths.EngineCurrentLink("node"),
		Arch:        "x64",
	}

	if fileExists(filepath.Join(ctx.CurrentLink, "node.exe")) {
		ctx.NodeExe = filepath.Join(ctx.CurrentLink, "node.exe")
	}
	ctx.NPMCLI = filepath.Join(ctx.CurrentLink, "node_modules", "npm", "bin", "npm-cli.js")

	if id := currentNodeID(ctx.CurrentLink); id != "" {
		ctx.ID = id
		ctx.Version, ctx.Arch, ctx.Major = parseNodeID(id)
	}
	if meta, ok := readNodeMetaFile(ctx.CurrentLink); ok {
		if ctx.Arch == "" && meta.Arch != "" {
			ctx.Arch = strings.ToLower(meta.Arch)
		}
		ctx.ABI = meta.Modules
		ctx.NPMVersion = meta.NPM
		ctx.Meta = map[string]string{
			"lts":      meta.LTS,
			"npm":      meta.NPM,
			"modules":  meta.Modules,
			"date":     meta.Date,
			"security": fmt.Sprintf("%t", meta.Security),
		}
	}
	if ctx.Version == "" && ctx.NodeExe != "" {
		result := t.execManager(CommandSpec{Name: ctx.NodeExe, Args: []string{"--version"}})
		if result.Err == nil {
			ctx.Version = strings.TrimPrefix(strings.TrimSpace(result.Stdout), "v")
			if matches := nodeIDPattern.FindStringSubmatch(fmt.Sprintf("node-v%s-win-%s", ctx.Version, ctx.Arch)); len(matches) > 2 {
				ctx.Version = strings.ToLower(matches[1])
			}
			parts := strings.SplitN(ctx.Version, ".", 2)
			if len(parts) > 0 {
				_, _ = fmt.Sscanf(parts[0], "%d", &ctx.Major)
			}
		}
	}
	return ctx
}

func fileExists(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && !fi.IsDir()
}

func dirExists(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.IsDir()
}

func pathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
