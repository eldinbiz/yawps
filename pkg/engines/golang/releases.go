package golang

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

type rawGoFile struct {
	Filename string `json:"filename"`
	OS       string `json:"os"`
	Arch     string `json:"arch"`
	SHA256   string `json:"sha256"`
	Size     int64  `json:"size"`
	Kind     string `json:"kind"`
}

type rawGoRelease struct {
	Version string      `json:"version"`
	Stable  bool        `json:"stable"`
	Files   []rawGoFile `json:"files"`
}

var (
	branchRegex  = regexp.MustCompile(`^(\d+\.\d+)`)
	goVerRegex   = regexp.MustCompile(`(?i)^(\d+)\.(\d+)(?:\.(\d+))?(?:(alpha|beta|rc)(\d*))?$`)
	preRelMarker = regexp.MustCompile(`(?i)(rc|beta|alpha)`)
)

type parsedGoVersion struct {
	major    int
	minor    int
	patch    int
	stage    int // 3=stable, 2=rc, 1=beta, 0=alpha, -1=other
	stageNum int
}

func parseGoVersion(v string) parsedGoVersion {
	clean := strings.TrimSpace(v)
	clean = strings.TrimPrefix(strings.ToLower(clean), "go-")
	clean = strings.TrimPrefix(clean, "go")

	matches := goVerRegex.FindStringSubmatch(clean)
	if len(matches) == 0 {
		return parsedGoVersion{stage: -1}
	}

	major, _ := strconv.Atoi(matches[1])
	minor, _ := strconv.Atoi(matches[2])
	patch := 0
	if matches[3] != "" {
		patch, _ = strconv.Atoi(matches[3])
	}

	stage := 3
	stageNum := 0
	if matches[4] != "" {
		switch strings.ToLower(matches[4]) {
		case "rc":
			stage = 2
		case "beta":
			stage = 1
		case "alpha":
			stage = 0
		default:
			stage = -1
		}
		if matches[5] != "" {
			stageNum, _ = strconv.Atoi(matches[5])
		}
	}

	return parsedGoVersion{
		major:    major,
		minor:    minor,
		patch:    patch,
		stage:    stage,
		stageNum: stageNum,
	}
}

// CompareGoVersions compares two Go version strings (1 if v1 > v2, -1 if v1 < v2, 0 if equal).
// Handles 2-part versions (1.20 == 1.20.0) and pre-release precedence (stable > rc > beta > alpha).
func CompareGoVersions(v1, v2 string) int {
	p1 := parseGoVersion(v1)
	p2 := parseGoVersion(v2)

	if p1.major != p2.major {
		if p1.major > p2.major {
			return 1
		}
		return -1
	}
	if p1.minor != p2.minor {
		if p1.minor > p2.minor {
			return 1
		}
		return -1
	}
	if p1.patch != p2.patch {
		if p1.patch > p2.patch {
			return 1
		}
		return -1
	}
	if p1.stage != p2.stage {
		if p1.stage > p2.stage {
			return 1
		}
		return -1
	}
	if p1.stageNum != p2.stageNum {
		if p1.stageNum > p2.stageNum {
			return 1
		}
		return -1
	}
	return 0
}

func extractBranch(version string) string {
	clean := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(version)), "go")
	if m := branchRegex.FindStringSubmatch(clean); len(m) > 1 {
		return m[1]
	}
	return clean
}

func normalizeArch(arch string) string {
	a := strings.ToLower(strings.TrimSpace(arch))
	switch a {
	case "", "x64", "amd64":
		return "amd64"
	case "x86", "386":
		return "386"
	case "arm64":
		return "arm64"
	default:
		return a
	}
}

func isSupportedWindowsArch(arch string) bool {
	switch strings.ToLower(strings.TrimSpace(arch)) {
	case "amd64", "386", "arm64":
		return true
	default:
		return false
	}
}

func archOrderRank(arch string) int {
	switch strings.ToLower(arch) {
	case "amd64":
		return 3
	case "arm64":
		return 2
	case "386":
		return 1
	default:
		return 0
	}
}

func formatSizeBytes(size int64) string {
	if size <= 0 {
		return "Unknown"
	}
	mb := float64(size) / (1024 * 1024)
	return fmt.Sprintf("%.1f MB", mb)
}

func (e *Engine) FetchRemote() ([]runtime.ReleaseInfo, error) {
	req, err := http.NewRequest("GET", e.releasesURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "YAWPS/0.2.0")

	resp, err := e.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch Go releases: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch Go releases: HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var rawReleases []rawGoRelease
	if err := json.Unmarshal(body, &rawReleases); err != nil {
		return nil, fmt.Errorf("failed to parse Go releases json: %w", err)
	}

	baseURL := strings.TrimRight(e.baseDownloadURL, "/") + "/"
	fallbackURL := strings.TrimRight(e.fallbackDownloadURL, "/") + "/"
	releases := make([]runtime.ReleaseInfo, 0)

	for _, entry := range rawReleases {
		ver := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(entry.Version)), "go")
		if ver == "" {
			continue
		}
		branch := extractBranch(ver)
		relType := "unstable"
		if entry.Stable {
			relType = "stable"
		}

		for _, file := range entry.Files {
			if !strings.EqualFold(file.OS, "windows") || !strings.EqualFold(file.Kind, "archive") {
				continue
			}
			arch := strings.ToLower(strings.TrimSpace(file.Arch))
			if !isSupportedWindowsArch(arch) || strings.TrimSpace(file.Filename) == "" {
				continue
			}

			id := fmt.Sprintf("go-%s-%s", ver, arch)
			releases = append(releases, runtime.ReleaseInfo{
				ID:         id,
				Branch:     branch,
				Version:    ver,
				Type:       relType,
				Compiler:   "gc",
				Arch:       arch,
				ZipName:    file.Filename,
				URL:        baseURL + file.Filename,
				ArchiveURL: fallbackURL + file.Filename,
				SHA256:     strings.TrimSpace(file.SHA256),
				Size:       formatSizeBytes(file.Size),
			})
		}
	}

	sort.Slice(releases, func(i, j int) bool {
		cmp := CompareGoVersions(releases[i].Version, releases[j].Version)
		if cmp != 0 {
			return cmp > 0
		}
		return archOrderRank(releases[i].Arch) > archOrderRank(releases[j].Arch)
	})

	return releases, nil
}

func cleanGoQuery(query string) string {
	q := strings.ToLower(strings.TrimSpace(query))
	q = strings.TrimPrefix(q, "go-")
	q = strings.TrimPrefix(q, "go")
	return strings.TrimSpace(q)
}

func (e *Engine) FindRelease(query, relType, arch string) (*runtime.ReleaseInfo, error) {
	normArch := normalizeArch(arch)
	normType := strings.ToLower(strings.TrimSpace(relType))
	if normType == "" {
		normType = "stable"
	}

	releases, err := e.FetchRemote()
	if err != nil {
		return nil, err
	}

	trimmed := strings.TrimSpace(query)
	cleanQuery := cleanGoQuery(trimmed)

	// 1. Exact ID match (case-insensitive)
	if trimmed != "" {
		for _, r := range releases {
			if strings.EqualFold(r.ID, trimmed) {
				rCopy := r
				return &rCopy, nil
			}
		}
	}

	matchesStability := func(r runtime.ReleaseInfo, allowExplicitPre bool) bool {
		if allowExplicitPre {
			return true
		}
		switch normType {
		case "all":
			return true
		case "unstable":
			return strings.EqualFold(r.Type, "unstable")
		default:
			return strings.EqualFold(r.Type, "stable")
		}
	}

	// 2. "latest" or empty query
	if cleanQuery == "" || cleanQuery == "latest" {
		for _, r := range releases {
			if strings.EqualFold(r.Arch, normArch) && matchesStability(r, false) {
				rCopy := r
				return &rCopy, nil
			}
		}
	}

	explicitPre := preRelMarker.MatchString(cleanQuery)

	// 3. Exact match on Version (explicit pre-release versions match even under default stable filter)
	for _, r := range releases {
		if strings.EqualFold(r.Version, cleanQuery) &&
			strings.EqualFold(r.Arch, normArch) &&
			matchesStability(r, explicitPre) {
			rCopy := r
			return &rCopy, nil
		}
	}

	// 4. Branch match or dotted prefix (e.g. "1.24" or "1")
	for _, r := range releases {
		if (strings.EqualFold(r.Branch, cleanQuery) || strings.HasPrefix(strings.ToLower(r.Version), cleanQuery+".")) &&
			strings.EqualFold(r.Arch, normArch) &&
			matchesStability(r, explicitPre) {
			rCopy := r
			return &rCopy, nil
		}
	}

	return nil, fmt.Errorf("no Go release found matching query: '%s' (%s)", query, normArch)
}
