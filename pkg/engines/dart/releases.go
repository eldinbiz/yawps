package dart

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"yawps/pkg/runtime"
)

type gcsListResponse struct {
	Prefixes      []string `json:"prefixes"`
	NextPageToken string   `json:"nextPageToken"`
}

type dartVersionFile struct {
	Version string `json:"version"`
}

type parsedDartVersion struct {
	major int
	minor int
	patch int
	pre   []string
	valid bool
}

var branchQueryRegex = regexp.MustCompile(`^[0-9]+(?:\.[0-9]+)?$`)

func parseDartVersion(v string) parsedDartVersion {
	clean := strings.ToLower(strings.TrimSpace(v))
	clean = strings.TrimPrefix(clean, "v")
	if clean == "" {
		return parsedDartVersion{}
	}

	core := clean
	pre := ""
	if idx := strings.IndexByte(clean, '-'); idx >= 0 {
		core = clean[:idx]
		pre = clean[idx+1:]
	}

	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return parsedDartVersion{}
	}
	nums := make([]int, 3)
	for i, part := range parts {
		if part == "" {
			return parsedDartVersion{}
		}
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			return parsedDartVersion{}
		}
		nums[i] = n
	}

	parsed := parsedDartVersion{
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

func dartBranch(v string) string {
	p := parseDartVersion(v)
	if !p.valid {
		return ""
	}
	return fmt.Sprintf("%d.%d", p.major, p.minor)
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

func comparePrereleaseIdentifiers(a, b string) int {
	aNum, aErr := strconv.Atoi(a)
	bNum, bErr := strconv.Atoi(b)
	switch {
	case aErr == nil && bErr == nil:
		return sign(aNum - bNum)
	case aErr == nil:
		return -1
	case bErr == nil:
		return 1
	default:
		return strings.Compare(a, b)
	}
}

// CompareDartVersions compares Dart SemVer strings using SemVer 2.0 precedence.
func CompareDartVersions(v1, v2 string) int {
	p1 := parseDartVersion(v1)
	p2 := parseDartVersion(v2)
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

// NormalizeDartArch maps user/CLI architecture aliases to official Dart SDK names.
func NormalizeDartArch(arch string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(arch)) {
	case "", "x64", "amd64", "x86_64":
		return "x64", true
	case "arm64", "aarch64":
		return "arm64", true
	case "ia32", "x86", "386", "i386":
		return "ia32", true
	default:
		return "", false
	}
}

func dartArchOrderRank(arch string) int {
	switch strings.ToLower(strings.TrimSpace(arch)) {
	case "x64":
		return 3
	case "arm64":
		return 2
	case "ia32":
		return 1
	default:
		return 0
	}
}

func dartChannelOrderRank(ch string) int {
	switch strings.ToLower(strings.TrimSpace(ch)) {
	case "stable":
		return 3
	case "beta":
		return 2
	case "dev":
		return 1
	default:
		return 0
	}
}

func normalizeDartChannel(ch string) string {
	switch strings.ToLower(strings.TrimSpace(ch)) {
	case "", "stable":
		return "stable"
	case "beta":
		return "beta"
	case "dev":
		return "dev"
	case "all":
		return "all"
	default:
		return strings.ToLower(strings.TrimSpace(ch))
	}
}

func supportedDartArches(version string) []string {
	arches := []string{"x64"}
	if CompareDartVersions(version, "3.3.0") >= 0 {
		arches = append(arches, "arm64")
	}
	if CompareDartVersions(version, "3.8.0") < 0 {
		arches = append(arches, "ia32")
	}
	return arches
}

func (e *Engine) buildRelease(version, channel, arch string) runtime.ReleaseInfo {
	zipName := fmt.Sprintf("dartsdk-windows-%s-release.zip", arch)
	baseURL := strings.TrimRight(e.baseDownloadURL, "/")
	return runtime.ReleaseInfo{
		ID:       fmt.Sprintf("dart-%s-%s", version, arch),
		Branch:   dartBranch(version),
		Version:  version,
		Type:     channel,
		Compiler: "",
		Arch:     arch,
		ZipName:  zipName,
		URL:      fmt.Sprintf("%s/channels/%s/release/%s/sdk/%s", baseURL, channel, version, zipName),
		SHA256:   "",
		Size:     "",
		Meta: map[string]string{
			"channel": channel,
		},
	}
}

func (e *Engine) fetchChannelVersions(channel string) ([]string, error) {
	prefix := fmt.Sprintf("channels/%s/release/", channel)
	seen := make(map[string]struct{})
	versions := make([]string, 0)
	pageToken := ""

	baseListURL := strings.TrimRight(e.gcsListURL, "/")
	for {
		u := fmt.Sprintf("%s?prefix=%s&delimiter=/&maxResults=1000", baseListURL, url.QueryEscape(prefix))
		if pageToken != "" {
			u += "&pageToken=" + url.QueryEscape(pageToken)
		}

		req, err := http.NewRequest("GET", u, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to build Dart catalog request (%s): %w", channel, err)
		}
		req.Header.Set("User-Agent", UserAgent)

		resp, err := e.httpClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch Dart %s releases: %w", channel, err)
		}
		body, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("failed to fetch Dart %s releases: HTTP %d", channel, resp.StatusCode)
		}
		if readErr != nil {
			return nil, fmt.Errorf("failed to read Dart %s releases response: %w", channel, readErr)
		}

		var parsed gcsListResponse
		if err := json.Unmarshal(body, &parsed); err != nil {
			return nil, fmt.Errorf("failed to parse Dart %s releases JSON: %w", channel, err)
		}

		for _, rawPrefix := range parsed.Prefixes {
			ver := strings.TrimPrefix(rawPrefix, prefix)
			ver = strings.TrimSuffix(ver, "/")
			ver = strings.TrimSpace(ver)
			if ver == "" || strings.EqualFold(ver, "latest") {
				continue
			}
			if !parseDartVersion(ver).valid {
				continue
			}
			key := strings.ToLower(ver)
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			versions = append(versions, ver)
		}

		if strings.TrimSpace(parsed.NextPageToken) == "" {
			break
		}
		pageToken = parsed.NextPageToken
	}

	return versions, nil
}

// FetchRemote queries official Dart GCS stable and beta listings, parses SemVer,
// and returns releases sorted newest first.
func (e *Engine) FetchRemote() ([]runtime.ReleaseInfo, error) {
	releases := make([]runtime.ReleaseInfo, 0)
	for _, channel := range []string{"stable", "beta"} {
		versions, err := e.fetchChannelVersions(channel)
		if err != nil {
			return nil, err
		}
		for _, ver := range versions {
			for _, arch := range supportedDartArches(ver) {
				releases = append(releases, e.buildRelease(ver, channel, arch))
			}
		}
	}

	sort.SliceStable(releases, func(i, j int) bool {
		if cmp := CompareDartVersions(releases[i].Version, releases[j].Version); cmp != 0 {
			return cmp > 0
		}
		if rankI, rankJ := dartChannelOrderRank(releases[i].Type), dartChannelOrderRank(releases[j].Type); rankI != rankJ {
			return rankI > rankJ
		}
		return dartArchOrderRank(releases[i].Arch) > dartArchOrderRank(releases[j].Arch)
	})
	return releases, nil
}

func (e *Engine) fetchLatestChannelVersion(channel string) (string, error) {
	baseURL := strings.TrimRight(e.baseDownloadURL, "/")
	verURL := fmt.Sprintf("%s/channels/%s/release/latest/VERSION", baseURL, channel)
	req, err := http.NewRequest("GET", verURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", UserAgent)

	resp, err := e.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to fetch Dart %s latest VERSION: %w", channel, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to fetch Dart %s latest VERSION: HTTP %d", channel, resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	var payload dartVersionFile
	if err := json.Unmarshal(body, &payload); err != nil {
		return "", fmt.Errorf("failed to parse Dart %s VERSION JSON: %w", channel, err)
	}
	ver := strings.TrimSpace(payload.Version)
	if !parseDartVersion(ver).valid {
		return "", fmt.Errorf("invalid Dart version '%s' in %s VERSION", payload.Version, channel)
	}
	return ver, nil
}

func isDevQuery(query, channel string) bool {
	if strings.EqualFold(strings.TrimSpace(channel), "dev") {
		return true
	}
	lower := strings.ToLower(strings.TrimSpace(query))
	if lower == "dev" {
		return true
	}
	if strings.Contains(lower, ".dev") || strings.HasSuffix(lower, "-dev") {
		return true
	}
	return false
}

func stripDartIDQuery(query string) (version string, embeddedArch string, hadID bool) {
	trimmed := strings.TrimSpace(query)
	if matches := dartIDRegex.FindStringSubmatch(trimmed); len(matches) == 3 {
		return strings.ToLower(matches[1]), strings.ToLower(matches[2]), true
	}
	clean := strings.TrimPrefix(strings.ToLower(trimmed), "v")
	return clean, "", false
}

// FindRelease resolves latest, stable, beta, explicit dev, exact versions/IDs,
// and major.minor prefixes for the normalized Dart architecture.
func (e *Engine) FindRelease(query, relType, arch string) (*runtime.ReleaseInfo, error) {
	normArch, ok := NormalizeDartArch(arch)
	if !ok {
		return nil, fmt.Errorf("unsupported Dart architecture '%s' (expected x64, arm64, or ia32)", arch)
	}

	trimmed := strings.TrimSpace(query)
	cleanQuery, embeddedArch, hadID := stripDartIDQuery(trimmed)
	if strings.TrimSpace(arch) == "" && hadID && embeddedArch != "" {
		normArch = embeddedArch
	}

	normChannel := normalizeDartChannel(relType)

	// Explicit dev channel/snapshot resolution without crawling channels/dev/release/.
	if isDevQuery(trimmed, normChannel) {
		if trimmed == "" || strings.EqualFold(trimmed, "dev") || strings.EqualFold(trimmed, "latest") {
			ver, err := e.fetchLatestChannelVersion("dev")
			if err != nil {
				return nil, err
			}
			rel := e.buildRelease(ver, "dev", normArch)
			return &rel, nil
		}
		if parseDartVersion(cleanQuery).valid {
			rel := e.buildRelease(cleanQuery, "dev", normArch)
			return &rel, nil
		}
		return nil, fmt.Errorf("invalid explicit Dart dev version query: '%s'", query)
	}

	// Fast resolution for latest / stable / beta via latest/VERSION when available.
	if trimmed == "" || strings.EqualFold(trimmed, "latest") || strings.EqualFold(trimmed, "stable") || strings.EqualFold(trimmed, "beta") {
		targetChannel := normChannel
		switch {
		case strings.EqualFold(trimmed, "beta"):
			targetChannel = "beta"
		case strings.EqualFold(trimmed, "stable"):
			targetChannel = "stable"
		case targetChannel == "" || targetChannel == "all":
			targetChannel = "stable"
		}
		if ver, err := e.fetchLatestChannelVersion(targetChannel); err == nil {
			rel := e.buildRelease(ver, targetChannel, normArch)
			return &rel, nil
		}
	}

	releases, err := e.FetchRemote()
	if err != nil {
		return nil, err
	}

	// 1. Exact ID match.
	for _, rel := range releases {
		if strings.EqualFold(rel.ID, trimmed) {
			if strings.EqualFold(rel.Arch, normArch) || strings.TrimSpace(arch) == "" {
				copyRel := rel
				return &copyRel, nil
			}
		}
	}

	// Filter catalog by requested channel policy.
	matchesChannel := func(rel runtime.ReleaseInfo) bool {
		if normChannel == "all" {
			return true
		}
		if strings.Contains(cleanQuery, ".beta") || strings.Contains(cleanQuery, "-beta") {
			return strings.EqualFold(rel.Type, "beta")
		}
		return strings.EqualFold(rel.Type, normChannel)
	}

	// Re-handle latest / stable / beta fallback against catalog if VERSION fetch failed.
	if trimmed == "" || strings.EqualFold(trimmed, "latest") || strings.EqualFold(trimmed, "stable") || strings.EqualFold(trimmed, "beta") {
		fallbackCh := normChannel
		if strings.EqualFold(trimmed, "beta") {
			fallbackCh = "beta"
		} else if strings.EqualFold(trimmed, "stable") || fallbackCh == "" {
			fallbackCh = "stable"
		}
		for _, rel := range releases {
			if (fallbackCh == "all" || strings.EqualFold(rel.Type, fallbackCh)) && strings.EqualFold(rel.Arch, normArch) {
				copyRel := rel
				return &copyRel, nil
			}
		}
	}

	// 2. Exact version match (preferring requested channel/arch, falling back to any catalog entry
	//    so legacy versions requested on arm64/ia32 can attempt .sha256sum cleanly at install time).
	var anyChannelVersionMatch *runtime.ReleaseInfo
	for _, rel := range releases {
		if !strings.EqualFold(rel.Version, cleanQuery) {
			continue
		}
		if matchesChannel(rel) && strings.EqualFold(rel.Arch, normArch) {
			copyRel := rel
			return &copyRel, nil
		}
		if anyChannelVersionMatch == nil {
			built := e.buildRelease(rel.Version, rel.Type, normArch)
			anyChannelVersionMatch = &built
		}
	}
	if anyChannelVersionMatch != nil {
		return anyChannelVersionMatch, nil
	}

	// 3. Branch / major.minor prefix match (highest patch first because releases are sorted desc).
	if branchQueryRegex.MatchString(cleanQuery) {
		prefix := cleanQuery + "."
		var anyArchMatch *runtime.ReleaseInfo
		for _, rel := range releases {
			if !strings.HasPrefix(strings.ToLower(rel.Version), prefix) {
				continue
			}
			if !matchesChannel(rel) {
				continue
			}
			if strings.EqualFold(rel.Arch, normArch) {
				copyRel := rel
				return &copyRel, nil
			}
			if anyArchMatch == nil {
				built := e.buildRelease(rel.Version, rel.Type, normArch)
				anyArchMatch = &built
			}
		}
		if anyArchMatch != nil {
			return anyArchMatch, nil
		}
	}

	return nil, fmt.Errorf("no Dart release found matching query: '%s' (%s)", query, normArch)
}
