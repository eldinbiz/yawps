package flutter

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"yawps/pkg/runtime"
)

type rawFlutterCatalog struct {
	BaseURL        string              `json:"base_url"`
	CurrentRelease map[string]string   `json:"current_release"`
	Releases       []rawFlutterRelease `json:"releases"`
}

type rawFlutterRelease struct {
	Hash           string `json:"hash"`
	Channel        string `json:"channel"`
	Version        string `json:"version"`
	DartSDKVersion string `json:"dart_sdk_version"`
	DartSDKArch    string `json:"dart_sdk_arch"`
	ReleaseDate    string `json:"release_date"`
	Archive        string `json:"archive"`
	SHA256         string `json:"sha256"`
}

type parsedFlutterVersion struct {
	major int
	minor int
	patch int
	pre   []string
	valid bool
}

var branchQueryRegex = regexp.MustCompile(`^[0-9]+(?:\.[0-9]+)?$`)

func normalizeFlutterVersionString(v string) string {
	clean := strings.TrimSpace(v)
	clean = strings.TrimPrefix(strings.TrimPrefix(clean, "v"), "V")
	return clean
}

func parseFlutterVersion(v string) parsedFlutterVersion {
	clean := strings.ToLower(normalizeFlutterVersionString(v))
	if clean == "" {
		return parsedFlutterVersion{}
	}

	core := clean
	pre := ""
	if idx := strings.IndexByte(clean, '-'); idx >= 0 {
		core = clean[:idx]
		pre = clean[idx+1:]
	}

	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return parsedFlutterVersion{}
	}
	nums := make([]int, 3)
	for i, part := range parts {
		if part == "" {
			return parsedFlutterVersion{}
		}
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			return parsedFlutterVersion{}
		}
		nums[i] = n
	}

	parsed := parsedFlutterVersion{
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

func flutterBranch(v string) string {
	p := parseFlutterVersion(v)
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

// CompareFlutterVersions compares Flutter SemVer strings using SemVer precedence.
func CompareFlutterVersions(v1, v2 string) int {
	p1 := parseFlutterVersion(v1)
	p2 := parseFlutterVersion(v2)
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

// NormalizeFlutterArch validates that the requested Windows Flutter architecture is x64.
func NormalizeFlutterArch(arch string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(arch)) {
	case "", "x64", "amd64", "x86_64":
		return "x64", true
	default:
		return "", false
	}
}

func normalizeFlutterChannel(ch string) string {
	switch strings.ToLower(strings.TrimSpace(ch)) {
	case "", "stable":
		return "stable"
	case "beta":
		return "beta"
	case "all":
		return "all"
	default:
		return strings.ToLower(strings.TrimSpace(ch))
	}
}

func channelRank(ch string) int {
	switch strings.ToLower(strings.TrimSpace(ch)) {
	case "stable":
		return 2
	case "beta":
		return 1
	default:
		return 0
	}
}

// FetchRemote fetches releases_windows.json and normalizes stable and beta releases.
func (e *Engine) FetchRemote() ([]runtime.ReleaseInfo, error) {
	req, err := http.NewRequest("GET", e.releasesURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", UserAgent)

	resp, err := e.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch Flutter releases: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch Flutter releases: HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var catalog rawFlutterCatalog
	if err := json.Unmarshal(body, &catalog); err != nil {
		return nil, fmt.Errorf("failed to parse Flutter releases JSON: %w", err)
	}

	baseURL := strings.TrimRight(strings.TrimSpace(catalog.BaseURL), "/")
	releases := make([]runtime.ReleaseInfo, 0, len(catalog.Releases))
	seen := make(map[string]struct{})

	for _, entry := range catalog.Releases {
		ch := strings.ToLower(strings.TrimSpace(entry.Channel))
		if ch != "stable" && ch != "beta" {
			continue
		}
		version := normalizeFlutterVersionString(entry.Version)
		if !parseFlutterVersion(version).valid {
			continue
		}
		archivePath := strings.TrimLeft(strings.TrimSpace(entry.Archive), "/")
		if archivePath == "" {
			continue
		}
		id := fmt.Sprintf("flutter-%s-%s", strings.ToLower(version), ch)
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}

		zipName := path.Base(archivePath)
		dlURL := archivePath
		if baseURL != "" && !strings.HasPrefix(strings.ToLower(archivePath), "http://") && !strings.HasPrefix(strings.ToLower(archivePath), "https://") {
			dlURL = baseURL + "/" + archivePath
		}

		dartArch := strings.TrimSpace(entry.DartSDKArch)
		if dartArch == "" {
			dartArch = "x64"
		}

		releases = append(releases, runtime.ReleaseInfo{
			ID:       id,
			Branch:   flutterBranch(version),
			Version:  version,
			Type:     ch,
			Compiler: "",
			Arch:     "x64",
			ZipName:  zipName,
			URL:      dlURL,
			SHA256:   strings.ToLower(strings.TrimSpace(entry.SHA256)),
			Size:     "",
			Meta: map[string]string{
				"channel":          ch,
				"dart_sdk_version": strings.TrimSpace(entry.DartSDKVersion),
				"dart_sdk_arch":    dartArch,
				"release_date":     strings.TrimSpace(entry.ReleaseDate),
				"hash":             strings.TrimSpace(entry.Hash),
			},
		})
	}

	sort.SliceStable(releases, func(i, j int) bool {
		if cmp := CompareFlutterVersions(releases[i].Version, releases[j].Version); cmp != 0 {
			return cmp > 0
		}
		return channelRank(releases[i].Type) > channelRank(releases[j].Type)
	})
	return releases, nil
}

// FindRelease resolves latest, stable, beta, exact versions/IDs, and major.minor branches.
func (e *Engine) FindRelease(query, relType, arch string) (*runtime.ReleaseInfo, error) {
	if _, ok := NormalizeFlutterArch(arch); !ok {
		return nil, fmt.Errorf("unsupported Flutter architecture '%s': official Windows Flutter SDK bundles are distributed for x64 only", arch)
	}

	releases, err := e.FetchRemote()
	if err != nil {
		return nil, err
	}

	trimmed := strings.TrimSpace(query)
	cleanQuery := strings.ToLower(normalizeFlutterVersionString(trimmed))
	normChannel := normalizeFlutterChannel(relType)

	matchesChannel := func(rel runtime.ReleaseInfo) bool {
		if normChannel == "all" {
			return true
		}
		if strings.Contains(cleanQuery, ".pre") {
			return strings.EqualFold(rel.Type, "beta")
		}
		return strings.EqualFold(rel.Type, normChannel)
	}

	if trimmed == "" || strings.EqualFold(trimmed, "latest") || strings.EqualFold(trimmed, "stable") || strings.EqualFold(trimmed, "beta") {
		targetChannel := normChannel
		switch {
		case strings.EqualFold(trimmed, "beta"):
			targetChannel = "beta"
		case strings.EqualFold(trimmed, "stable"):
			targetChannel = "stable"
		case targetChannel == "":
			targetChannel = "stable"
		}
		for _, rel := range releases {
			if targetChannel == "all" || strings.EqualFold(rel.Type, targetChannel) {
				copyRel := rel
				return &copyRel, nil
			}
		}
		return nil, fmt.Errorf("no Flutter %s release found", targetChannel)
	}

	// 1. Exact ID match.
	for _, rel := range releases {
		if strings.EqualFold(rel.ID, trimmed) {
			copyRel := rel
			return &copyRel, nil
		}
	}

	// 2. Exact version match (channel-filtered first, then any channel).
	for _, rel := range releases {
		if strings.EqualFold(rel.Version, cleanQuery) && matchesChannel(rel) {
			copyRel := rel
			return &copyRel, nil
		}
	}
	for _, rel := range releases {
		if strings.EqualFold(rel.Version, cleanQuery) {
			copyRel := rel
			return &copyRel, nil
		}
	}

	// 3. Major / major.minor prefix match (sorted newest first).
	if branchQueryRegex.MatchString(cleanQuery) {
		prefix := cleanQuery + "."
		for _, rel := range releases {
			if strings.HasPrefix(strings.ToLower(rel.Version), prefix) && matchesChannel(rel) {
				copyRel := rel
				return &copyRel, nil
			}
		}
	}

	return nil, fmt.Errorf("no Flutter release found matching query: '%s' (%s)", query, normChannel)
}
