package platform

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestMergeEnvRemovesUnsetAndOverridesCaseInsensitively(t *testing.T) {
	base := []string{
		"Path=C:\\one",
		"KEEP=1",
		"DROP=2",
		"Overridden=old",
		"NO_EQUALS",
	}
	got := MergeEnv(base, map[string]string{
		"OVERRIDDEN": "new",
		"ADDED":      "x",
	}, []string{"drop"})
	want := []string{
		"Path=C:\\one",
		"KEEP=1",
		"NO_EQUALS",
		"ADDED=x",
		"OVERRIDDEN=new",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("MergeEnv mismatch:\n got %#v\nwant %#v", got, want)
	}
}

func TestMergeEnvCollapsesCaseInsensitiveOverrides(t *testing.T) {
	got := MergeEnv([]string{"PATH=C:\\base", "KEEP=1"}, map[string]string{
		"Path": "C:\\one",
		"PATH": "C:\\two",
	}, nil)

	pathEntries := 0
	pathValue := ""
	for _, entry := range got {
		key := entry
		value := ""
		if eq := strings.IndexByte(entry, '='); eq >= 0 {
			key = entry[:eq]
			value = entry[eq+1:]
		}
		if strings.EqualFold(strings.TrimSpace(key), "PATH") {
			pathEntries++
			pathValue = value
		}
	}
	if pathEntries != 1 {
		t.Fatalf("expected one PATH override entry, got %d in %#v", pathEntries, got)
	}
	if pathValue != `C:\one` && pathValue != `C:\two` {
		t.Fatalf("expected one of the override values, got %q in %#v", pathValue, got)
	}
}

func TestMergeEnvUnsetIsCaseInsensitive(t *testing.T) {
	got := MergeEnv([]string{"Path=C:\\base", "KEEP=1"}, nil, []string{" pAtH "})
	if !reflect.DeepEqual(got, []string{"KEEP=1"}) {
		t.Fatalf("expected case-insensitive PATH removal, got %#v", got)
	}
}

func TestMergeCommandEnvUsesProcessEnvironment(t *testing.T) {
	t.Setenv("YAWPS_CMD_ENV_TEST", "base")
	got := MergeCommandEnv(map[string]string{"YAWPS_CMD_ENV_TEST": "override"}, nil)
	count := 0
	for _, entry := range got {
		if strings.EqualFold(entry, "YAWPS_CMD_ENV_TEST=override") {
			count++
		}
		if strings.EqualFold(entry, "YAWPS_CMD_ENV_TEST=base") {
			t.Fatalf("expected base value to be removed, got %q", entry)
		}
	}
	if count != 1 {
		t.Fatalf("expected one overridden env entry, got %d in %#v", count, got)
	}
}

func TestNeutralTempDir(t *testing.T) {
	dir := t.TempDir()
	if got := NeutralTempDir(dir); got != dir {
		t.Fatalf("expected preferred temp dir %q, got %q", dir, got)
	}
	if got := NeutralTempDir(""); got == "" {
		t.Fatal("expected OS temp directory fallback")
	}
	missing := dir + string(os.PathSeparator) + "does-not-exist"
	if got := NeutralTempDir(missing); got == missing || got == "" {
		t.Fatalf("expected fallback for missing preferred dir, got %q", got)
	}
}
