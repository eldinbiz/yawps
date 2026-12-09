package php

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"yawps/pkg/runtime"
)

type rawZipEntry struct {
	Path   string `json:"path"`
	Size   string `json:"size"`
	SHA256 string `json:"sha256"`
}

type rawBuildEntry struct {
	MTime string      `json:"mtime"`
	Zip   rawZipEntry `json:"zip"`
}

var flavorRegex = regexp.MustCompile(`(?i)^(nts|ts)-([a-z0-9]+)-(x64|x86)$`)

// CompareVersions compares two PHP semver strings descending-compatible (1 if v1 > v2, -1 if v1 < v2, 0 if equal).
func CompareVersions(v1, v2 string) int {
	parts1 := parseVersionParts(v1)
	parts2 := parseVersionParts(v2)

	maxLen := len(parts1)
	if len(parts2) > maxLen {
		maxLen = len(parts2)
	}

	for i := 0; i < maxLen; i++ {
		p1, p2 := 0, 0
		if i < len(parts1) {
			p1 = parts1[i]
		}
		if i < len(parts2) {
			p2 = parts2[i]
		}
		if p1 != p2 {
			if p1 > p2 {
				return 1
			}
			return -1
		}
	}
	return 0
}

func parseVersionParts(v string) []int {
	clean := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(v)), "php-")
	tokens := strings.Split(clean, ".")
	parts := make([]int, 0, len(tokens))
	for _, tok := range tokens {
		numStr := ""
		for _, ch := range tok {
			if ch >= '0' && ch <= '9' {
				numStr += string(ch)
			} else {
				break
			}
		}
		if numStr != "" {
			n, _ := strconv.Atoi(numStr)
			parts = append(parts, n)
		} else {
			parts = append(parts, 0)
		}
	}
	return parts
}

func (e *Engine) FetchRemote() ([]runtime.ReleaseInfo, error) {
	req, err := http.NewRequest("GET", e.releasesURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "YAWPS/0.2.0")

	resp, err := e.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch PHP releases: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch PHP releases: HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var rawData map[string]map[string]json.RawMessage
	if err := json.Unmarshal(body, &rawData); err != nil {
		return nil, fmt.Errorf("failed to parse releases json: %w", err)
	}

	baseURL := strings.TrimRight(e.baseDownloadURL, "/") + "/"
	releases := make([]runtime.ReleaseInfo, 0)

	for branch, branchData := range rawData {
		var versionStr string
		if vRaw, ok := branchData["version"]; ok {
			_ = json.Unmarshal(vRaw, &versionStr)
		}
		if versionStr == "" {
			continue
		}

		for key, rawVal := range branchData {
			if key == "version" || key == "source" || strings.Contains(key, "pack") {
				continue
			}

			matches := flavorRegex.FindStringSubmatch(key)
			if len(matches) < 4 {
				continue
			}

			relType := strings.ToLower(matches[1])
			compiler := strings.ToLower(matches[2])
			arch := strings.ToLower(matches[3])

			var build rawBuildEntry
			if err := json.Unmarshal(rawVal, &build); err != nil {
				continue
			}
			if build.Zip.Path == "" {
				continue
			}

			size := build.Zip.Size
			if size == "" {
				size = "Unknown"
			}

			id := fmt.Sprintf("php-%s-%s-%s", versionStr, relType, arch)
			releases = append(releases, runtime.ReleaseInfo{
				ID:         id,
				Branch:     branch,
				Version:    versionStr,
				Type:       relType,
				Compiler:   compiler,
				Arch:       arch,
				ZipName:    build.Zip.Path,
				URL:        baseURL + build.Zip.Path,
				ArchiveURL: baseURL + "archives/" + build.Zip.Path,
				SHA256:     build.Zip.SHA256,
				Size:       size,
			})
		}
	}

	sort.Slice(releases, func(i, j int) bool {
		return CompareVersions(releases[i].Version, releases[j].Version) > 0
	})

	return releases, nil
}

func (e *Engine) FindRelease(query, relType, arch string) (*runtime.ReleaseInfo, error) {
	if relType == "" {
		relType = "nts"
	}
	if arch == "" {
		arch = "x64"
	}

	releases, err := e.FetchRemote()
	if err != nil {
		return nil, err
	}

	cleanQuery := strings.ToLower(strings.TrimPrefix(strings.ToLower(strings.TrimSpace(query)), "php-"))
	if cleanQuery == "" || cleanQuery == "latest" {
		for _, r := range releases {
			if strings.EqualFold(r.Type, relType) && strings.EqualFold(r.Arch, arch) {
				rCopy := r
				return &rCopy, nil
			}
		}
	}

	// 1. Case-insensitive exact match on ID
	for _, r := range releases {
		if strings.EqualFold(r.ID, strings.TrimSpace(query)) {
			rCopy := r
			return &rCopy, nil
		}
	}

	// 2. Exact match on Version
	for _, r := range releases {
		if strings.EqualFold(r.Version, cleanQuery) && strings.EqualFold(r.Type, relType) && strings.EqualFold(r.Arch, arch) {
			rCopy := r
			return &rCopy, nil
		}
	}

	// 3. Branch match or dotted major prefix (e.g. "8.3" or "8")
	for _, r := range releases {
		if (r.Branch == cleanQuery || strings.HasPrefix(r.Version, cleanQuery+".")) &&
			strings.EqualFold(r.Type, relType) && strings.EqualFold(r.Arch, arch) {
			rCopy := r
			return &rCopy, nil
		}
	}

	return nil, fmt.Errorf("no PHP release found matching query: '%s' (%s %s)", query, strings.ToUpper(relType), arch)
}
