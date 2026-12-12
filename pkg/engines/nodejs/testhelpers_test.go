package nodejs

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"yawps/pkg/platform"
)

const nodeCatalogFixture = `[
  {
    "version": "v27.0.0-rc.1",
    "date": "2025-06-01",
    "files": ["linux-x64", "win-x64-zip", "win-arm64-zip", "win-x64-msi"],
    "npm": "11.0.0",
    "modules": "140",
    "lts": false,
    "security": false
  },
  {
    "version": "v26.15.0",
    "date": "2025-05-01",
    "files": ["linux-x64", "win-x64-zip", "win-arm64-zip", "win-x64-msi"],
    "npm": "11.0.0",
    "modules": "140",
    "lts": false,
    "security": true
  },
  {
    "version": "v25.0.0-rc.1",
    "date": "2025-04-01",
    "files": ["linux-x64", "win-x64-zip"],
    "npm": "10.9.0",
    "modules": "137",
    "lts": false,
    "security": false
  },
  {
    "version": "v24.11.1",
    "date": "2025-03-01",
    "files": ["linux-x64", "win-x64-zip", "win-x86-zip", "win-x64-msi", "win-x64-7z"],
    "npm": "10.9.0",
    "modules": "137",
    "lts": "Krypton",
    "security": false
  },
  {
    "version": "v23.5.0",
    "date": "2025-02-01",
    "files": ["linux-x64", "win-x64-zip"],
    "npm": "10.8.0",
    "modules": "131",
    "lts": false,
    "security": false
  },
  {
    "version": "v22.11.0",
    "date": "2025-01-01",
    "files": ["linux-x64", "osx-x64-tar", "win-x64-msi"],
    "npm": "10.9.0",
    "modules": "127",
    "lts": "Jod",
    "security": false
  }
]`

func newNodeTestEngine(t *testing.T) (*Engine, *platform.Paths, *platform.MemoryEnvStore) {
	t.Helper()
	tmp := t.TempDir()
	paths := platform.NewPaths(filepath.Join(tmp, "yawps"))
	store := platform.NewMemoryEnvStore()
	env := platform.NewEnvManager(store)
	eng := NewEngine(paths, env, platform.NewDefaultJunctionOps())
	return eng, paths, store
}

type seedNodeOptions struct {
	LTS              string
	NPM              string
	Modules          string
	Date             string
	Security         bool
	MalformedSidecar bool
	SkipNodeExe      bool
	SkipNPMCLI       bool
}

func archFromNodeID(id string) string {
	if matches := nodeIDRegex.FindStringSubmatch(id); len(matches) > 2 {
		return matches[2]
	}
	return "x64"
}

func seedInstalledNode(t *testing.T, paths *platform.Paths, id string, opts seedNodeOptions) string {
	t.Helper()
	dir := filepath.Join(paths.EngineVersionsDir("node"), id)
	npmDir := filepath.Join(dir, "node_modules", "npm", "bin")
	if err := os.MkdirAll(npmDir, 0755); err != nil {
		t.Fatal(err)
	}
	if !opts.SkipNodeExe {
		if err := os.WriteFile(filepath.Join(dir, "node.exe"), []byte("node-exe"), 0755); err != nil {
			t.Fatal(err)
		}
	}
	if !opts.SkipNPMCLI {
		if err := os.WriteFile(filepath.Join(npmDir, "npm-cli.js"), []byte("npm-cli"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	if opts.NPM == "" {
		opts.NPM = "10.9.0"
	}
	if opts.Modules == "" {
		opts.Modules = "137"
	}
	if opts.Date == "" {
		opts.Date = "2025-03-01"
	}
	if opts.MalformedSidecar {
		if err := os.WriteFile(filepath.Join(dir, ".yawps-node.json"), []byte("{bad"), 0644); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	sidecar := nodeSidecar{
		LTS:      opts.LTS,
		NPM:      opts.NPM,
		Modules:  opts.Modules,
		Arch:     archFromNodeID(id),
		Date:     opts.Date,
		Security: opts.Security,
	}
	raw, err := json.MarshalIndent(sidecar, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".yawps-node.json"), append(raw, '\n'), 0644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func createNodeZip(t *testing.T, zipPath, id string, includeNPMCLI bool) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(zipPath), 0755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	add := func(name, body string) {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	add(id+"/node.exe", "node-exe-"+id)
	add(id+"/npm.cmd", "npm-cmd")
	if includeNPMCLI {
		add(id+"/node_modules/npm/bin/npm-cli.js", "npm-cli-js")
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}
