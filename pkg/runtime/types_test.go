package runtime

import (
	"encoding/json"
	"reflect"
	"testing"
)

func marshalObject(t *testing.T, v interface{}) map[string]interface{} {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var out map[string]interface{}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return out
}

func TestReleaseInfoMetaJSON(t *testing.T) {
	base := ReleaseInfo{
		ID:      "node-v24.11.1-win-x64",
		Version: "24.11.1",
	}

	if _, ok := marshalObject(t, base)["meta"]; ok {
		t.Fatal("expected nil Meta to be omitted")
	}

	empty := base
	empty.Meta = map[string]string{}
	if _, ok := marshalObject(t, empty)["meta"]; ok {
		t.Fatal("expected empty Meta map to be omitted")
	}

	withMeta := base
	withMeta.Meta = map[string]string{
		"lts":      "krypton",
		"npm":      "10.9.0",
		"modules":  "137",
		"date":     "2025-01-01",
		"security": "true",
	}
	got := marshalObject(t, withMeta)["meta"]
	want := map[string]interface{}{
		"lts":      "krypton",
		"npm":      "10.9.0",
		"modules":  "137",
		"date":     "2025-01-01",
		"security": "true",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected Meta JSON: got %#v want %#v", got, want)
	}
}

func TestVersionInfoMetaJSONRoundTrip(t *testing.T) {
	info := VersionInfo{
		ID:       "node-v24.11.1-win-x64",
		EngineID: "node",
		Version:  "24.11.1",
		Meta: map[string]string{
			"lts":      "krypton",
			"npm":      "10.9.0",
			"modules":  "137",
			"date":     "2025-01-01",
			"security": "false",
		},
	}

	raw, err := json.Marshal(info)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var decoded VersionInfo
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !reflect.DeepEqual(decoded.Meta, info.Meta) {
		t.Fatalf("Meta did not round-trip: got %#v want %#v", decoded.Meta, info.Meta)
	}

	// Nil and empty Meta must both be omitted from VersionInfo JSON.
	for name, meta := range map[string]map[string]string{"nil": nil, "empty": {}} {
		v := info
		v.Meta = meta
		if _, ok := marshalObject(t, v)["meta"]; ok {
			t.Fatalf("expected %s Meta to be omitted from VersionInfo JSON", name)
		}
	}
}

func TestCleanupResultWarningsNonNilJSON(t *testing.T) {
	res := CleanupResult{Warnings: []string{}}
	fields := marshalObject(t, res)
	warnings, ok := fields["warnings"]
	if !ok {
		t.Fatal("expected warnings field in CleanupResult JSON")
	}
	if warnings == nil {
		t.Fatal("expected warnings to serialize as [] rather than null")
	}
	if arr, ok := warnings.([]interface{}); !ok || len(arr) != 0 {
		t.Fatalf("expected empty warnings array, got %#v", warnings)
	}

	res.Warnings = append(res.Warnings, "preserved pre-existing PATH entry: C:\\Users\\test\\AppData\\Roaming\\npm")
	fields = marshalObject(t, res)
	warnings = fields["warnings"]
	if arr, ok := warnings.([]interface{}); !ok || len(arr) != 1 {
		t.Fatalf("expected one warning, got %#v", warnings)
	}
}

func TestCleanupWarnerInterface(t *testing.T) {
	var _ CleanupWarner = warningCapableTool{}
	if got := (warningCapableTool{}).CleanupWarnings(); !reflect.DeepEqual(got, []string{"warning"}) {
		t.Fatalf("unexpected CleanupWarnings result: %#v", got)
	}
}

type warningCapableTool struct{}

func (warningCapableTool) CleanupWarnings() []string { return []string{"warning"} }
