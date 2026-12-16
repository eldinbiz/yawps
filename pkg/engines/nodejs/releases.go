package nodejs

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

type rawNodeRelease struct {
	Version  string          `json:"version"`
	Date     string          `json:"date"`
	Files    []string        `json:"files"`
	NPM      string          `json:"npm"`
	Modules  string          `json:"modules"`
	LTS      json.RawMessage `json:"lts"`
	Security bool            `json:"security"`
}

type parsedNodeVersion struct {
	major int
	minor int
	patch int
	pre   []string
	valid bool
}

var majorQueryRegex = regexp.MustCompile(`^[0-9]+(?:\.[0-9]+)?$`)

func parseNodeVersion(v string) parsedNodeVersion {
	clean := strings.ToLower(strings.TrimSpace(v))
	clean = strings.TrimPrefix(clean, "v")
	if clean == "" {
		return parsedNodeVersion{}
	}

	core := clean
	pre := ""
	if idx := strings.IndexByte(clean, '-'); idx >= 0 {
		core = clean[:idx]
		pre = clean[idx+1:]
	}

	parts := strings.Split(core, ".")
	if len(parts) < 1 || len(parts) > 3 {
		return parsedNodeVersion{}
	}
	nums := make([]int, 3)
	for i, part := range parts {
		if part == "" {
			return parsedNodeVersion{}
		}
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			return parsedNodeVersion{}
		}
		nums[i] = n
	}

	parsed := parsedNodeVersion{
		major: nums[0],
		minor: nums[1],
		patch: nums[2],
		valid: true,
	}
	if pre != "" {
		parsed.pre = strings.Split(pre, ".")
	}
	return parsed
}

func isPrereleaseVersion(v string) bool {
	p := parseNodeVersion(v)
	return p.valid && len(p.pre) > 0
}

func queryIncludesPrerelease(query string) bool {
	clean := strings.ToLower(strings.TrimSpace(query))
	if clean == "" {
		return false
	}
	if isPrereleaseVersion(strings.TrimPrefix(clean, "v")) {
		return true
	}
	for _, marker := range []string{"-rc", "-beta", "-alpha", "-nightly", "-next"} {
		if strings.Contains(clean, marker) {
			return true
		}
	}
	return false
}

func versionMajor(v string) string {
	p := parseNodeVersion(v)
	if !p.valid {
		return strings.SplitN(strings.TrimPrefix(strings.TrimSpace(v), "v"), ".", 2)[0]
	}
	return strconv.Itoa(p.major)
}

func comparePrereleaseIdentifiers(a, b string) int {
	aNum, aErr := strconv.Atoi(a)
	bNum, bErr := strconv.Atoi(b)
	switch {
	case aErr == nil && bErr == nil:
		if aNum > bNum {
			return 1
		}
		if aNum < bNum {
			return -1
		}
		return 0
	case aErr == nil:
		return -1 // numeric identifiers have lower precedence than alphanumeric
	case bErr == nil:
		return 1
	default:
		return strings.Compare(a, b)
	}
}

// CompareNodeVersions compares Node version strings using semver precedence.
func CompareNodeVersions(v1, v2 string) int {
	p1 := parseNodeVersion(v1)
	p2 := parseNodeVersion(v2)
	if !p1.valid && !p2.valid {
		return strings.Compare(strings.ToLower(v1), strings.ToLower(v2))
	}
	if !p1.valid {
		return -1
	}
	if !p2.valid {
		return 1
	}

	if p1.major != p2.major {
		return sign(p1.major - p2.major)
	}
	if p1.minor != p2.minor {
		return sign(p1.minor - p2.minor)
	}
	if p1.patch != p2.patch {
		return sign(p1.patch - p2.patch)
	}
	switch {
	case len(p1.pre) == 0 && len(p2.pre) == 0:
		return 0
	case len(p1.pre) == 0:
		return 1
	case len(p2.pre) == 0:
		return -1
	}

	maxLen := len(p1.pre)
	if len(p2.pre) > maxLen {
		maxLen = len(p2.pre)
	}
	for i := 0; i < maxLen; i++ {
		if i >= len(p1.pre) {
			return -1
		}
		if i >= len(p2.pre) {
			return 1
		}
		if cmp := comparePrereleaseIdentifiers(p1.pre[i], p2.pre[i]); cmp != 0 {
			return cmp
		}
	}
	return 0
}

func sign(n int) int {
	switch {
	case n > 0:
		return 1
	case n < 0:
		return -1
	default:
		return 0
	}
}

func normalizeNodeArch(arch string) string {
	switch strings.ToLower(strings.TrimSpace(arch)) {
	case "", "x64", "amd64", "x86_64":
		return "x64"
	case "arm64", "aarch64":
		return "arm64"
	case "x86", "386", "ia32", "i386":
		return "x86"
	default:
		return strings.ToLower(strings.TrimSpace(arch))
	}
}

func nodeArchOrderRank(arch string) int {
	switch strings.ToLower(strings.TrimSpace(arch)) {
	case "x64":
		return 3
	case "arm64":
		return 2
	case "x86":
		return 1
	default:
		return 0
	}
}

func normalizeNodeChannel(channel string) string {
	switch strings.ToLower(strings.TrimSpace(channel)) {
	case "", "lts":
		return "lts"
	case "current":
		return "current"
	case "all":
		return "all"
	default:
		return strings.ToLower(strings.TrimSpace(channel))
	}
}

func releaseIsLTS(rel runtime.ReleaseInfo) bool {
	return strings.TrimSpace(rel.Meta["lts"]) != ""
}

func releaseIsPrerelease(rel runtime.ReleaseInfo) bool {
	return strings.EqualFold(rel.Type, "prerelease") || isPrereleaseVersion(rel.Version)
}

func parseNodeLTS(raw json.RawMessage) (string, bool) {
	if len(raw) == 0 {
		return "", false
	}
	var codename string
	if err := json.Unmarshal(raw, &codename); err == nil {
		codename = strings.TrimSpace(codename)
		return codename, codename != ""
	}
	var isLTS bool
	if err := json.Unmarshal(raw, &isLTS); err == nil {
		return "", isLTS
	}
	return "", false
}

func windowsArchFromFiles(files []string) []string {
	seen := map[string]struct{}{}
	for _, file := range files {
		switch strings.ToLower(strings.TrimSpace(file)) {
		case "win-x64-zip":
			seen["x64"] = struct{}{}
		case "win-arm64-zip":
			seen["arm64"] = struct{}{}
		case "win-x86-zip":
			seen["x86"] = struct{}{}
		}
	}
	arches := make([]string, 0, len(seen))
	for _, arch := range []string{"x64", "arm64", "x86"} {
		if _, ok := seen[arch]; ok {
			arches = append(arches, arch)
		}
	}
	return arches
}

// FetchRemote fetches and normalizes the Node.js release catalog.
func (e *Engine) FetchRemote() ([]runtime.ReleaseInfo, error) {
	req, err := http.NewRequest("GET", e.releasesURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", UserAgent)

	resp, err := e.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch Node releases: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch Node releases: HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var raw []rawNodeRelease
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("failed to parse Node releases json: %w", err)
	}

	baseURL := strings.TrimRight(e.baseDownloadURL, "/") + "/"
	fallbackURL := strings.TrimRight(e.fallbackDownloadURL, "/") + "/"
	releases := make([]runtime.ReleaseInfo, 0)
	for _, entry := range raw {
		version := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(entry.Version)), "v")
		if version == "" {
			continue
		}
		parsed := parseNodeVersion(version)
		if !parsed.valid {
			continue
		}
		ltsCodename, isLTS := parseNodeLTS(entry.LTS)
		relType := "current"
		switch {
		case len(parsed.pre) > 0:
			relType = "prerelease"
		case isLTS:
			relType = "lts"
		}

		meta := map[string]string{
			"lts":      ltsCodename,
			"npm":      strings.TrimSpace(entry.NPM),
			"modules":  strings.TrimSpace(entry.Modules),
			"date":     strings.TrimSpace(entry.Date),
			"security": strconv.FormatBool(entry.Security),
		}

		for _, arch := range windowsArchFromFiles(entry.Files) {
			id := fmt.Sprintf("node-v%s-win-%s", version, arch)
			zipName := id + ".zip"
			releases = append(releases, runtime.ReleaseInfo{
				ID:         id,
				Branch:     versionMajor(version),
				Version:    version,
				Type:       relType,
				Compiler:   "",
				Arch:       arch,
				ZipName:    zipName,
				URL:        baseURL + "v" + version + "/" + zipName,
				ArchiveURL: fallbackURL + "v" + version + "/" + zipName,
				SHA256:     "",
				Size:       "",
				Meta:       meta,
			})
		}
	}

	sort.SliceStable(releases, func(i, j int) bool {
		if cmp := CompareNodeVersions(releases[i].Version, releases[j].Version); cmp != 0 {
			return cmp > 0
		}
		return nodeArchOrderRank(releases[i].Arch) > nodeArchOrderRank(releases[j].Arch)
	})
	return releases, nil
}

// FilterReleases applies a channel and pre-release policy to sorted releases.
func FilterReleases(releases []runtime.ReleaseInfo, channel string, includePrerelease bool) []runtime.ReleaseInfo {
	normalized := normalizeNodeChannel(channel)
	out := make([]runtime.ReleaseInfo, 0, len(releases))
	for _, rel := range releases {
		if releaseIsPrerelease(rel) && !includePrerelease {
			continue
		}
		switch normalized {
		case "current":
			if releaseIsLTS(rel) {
				continue
			}
		case "all":
			// keep everything allowed by the pre-release policy
		default:
			if !releaseIsLTS(rel) {
				continue
			}
		}
		out = append(out, rel)
	}
	return out
}

// ListReleases returns catalog releases for a channel, newest first.
func (e *Engine) ListReleases(channel string, includePrerelease bool) ([]runtime.ReleaseInfo, error) {
	releases, err := e.FetchRemote()
	if err != nil {
		return nil, err
	}
	return FilterReleases(releases, channel, includePrerelease), nil
}

func allowPrerelease(rel runtime.ReleaseInfo, includePrerelease bool) bool {
	return includePrerelease || !releaseIsPrerelease(rel)
}

// FindRelease resolves a Node query using the catalog for the requested
// architecture. channel is lts, current, or all; arch defaults to x64.
func (e *Engine) FindRelease(query, channel, arch string, includePrerelease bool) (*runtime.ReleaseInfo, error) {
	arch = normalizeNodeArch(arch)
	releases, err := e.FetchRemote()
	if err != nil {
		return nil, err
	}

	candidates := make([]runtime.ReleaseInfo, 0)
	for _, rel := range releases {
		if strings.EqualFold(rel.Arch, arch) {
			candidates = append(candidates, rel)
		}
	}
	if len(candidates) == 0 {
		return nil, fmt.Errorf("no Node release found matching query: '%s' (%s)", query, arch)
	}

	trimmed := strings.TrimSpace(query)
	clean := strings.ToLower(strings.TrimPrefix(trimmed, "v"))
	explicitPre := queryIncludesPrerelease(trimmed)
	includePre := includePrerelease || explicitPre
	normalizedChannel := normalizeNodeChannel(channel)

	if trimmed == "" || clean == "latest" || clean == "lts" || clean == "current" {
		filterChannel := normalizedChannel
		switch clean {
		case "current":
			filterChannel = "current"
		case "lts":
			if normalizedChannel != "current" {
				filterChannel = "lts"
			}
		}
		filtered := FilterReleases(candidates, filterChannel, includePre)
		if len(filtered) == 0 {
			return nil, fmt.Errorf("no Node release found matching query: '%s' (%s)", query, arch)
		}
		rel := filtered[0]
		return &rel, nil
	}

	// 1. Exact release ID.
	for _, rel := range candidates {
		if strings.EqualFold(rel.ID, trimmed) && allowPrerelease(rel, includePre) {
			relCopy := rel
			return &relCopy, nil
		}
	}

	// 2. Exact version, including explicit pre-releases.
	for _, rel := range candidates {
		if strings.EqualFold(rel.Version, clean) && allowPrerelease(rel, includePre) {
			relCopy := rel
			return &relCopy, nil
		}
	}

	// 3. LTS codename, case-insensitive.
	for _, rel := range candidates {
		if codename := strings.TrimSpace(rel.Meta["lts"]); codename != "" &&
			strings.EqualFold(codename, trimmed) && allowPrerelease(rel, includePre) {
			relCopy := rel
			return &relCopy, nil
		}
	}

	// 4. Major (26) or major.minor (26.15), choosing the highest stable patch.
	// Pre-release matches are only used when no stable match exists.
	if majorQueryRegex.MatchString(clean) {
		prefix := clean + "."
		var preMatch *runtime.ReleaseInfo
		for _, rel := range candidates {
			if !strings.HasPrefix(strings.ToLower(rel.Version), prefix) {
				continue
			}
			if releaseIsPrerelease(rel) {
				if includePre && preMatch == nil {
					relCopy := rel
					preMatch = &relCopy
				}
				continue
			}
			relCopy := rel
			return &relCopy, nil
		}
		if preMatch != nil {
			return preMatch, nil
		}
	}

	return nil, fmt.Errorf("no Node release found matching query: '%s' (%s)", query, arch)
}
