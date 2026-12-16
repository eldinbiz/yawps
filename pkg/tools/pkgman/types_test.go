package pkgman

import (
	"encoding/json"
	"testing"
)

func marshalFields(t *testing.T, v interface{}) map[string]interface{} {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var fields map[string]interface{}
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return fields
}

func requireEmptyArray(t *testing.T, fields map[string]interface{}, key string) {
	t.Helper()
	value, ok := fields[key]
	if !ok {
		t.Fatalf("expected key %q in JSON", key)
	}
	arr, ok := value.([]interface{})
	if !ok {
		t.Fatalf("expected %q to be an array, got %#v", key, value)
	}
	if len(arr) != 0 {
		t.Fatalf("expected %q to be empty, got %#v", key, arr)
	}
}

func TestPackageManagerStatusJSONShape(t *testing.T) {
	status := NewPackageManagerStatus()
	status.ID = "npm"
	status.DisplayName = "npm"
	status.Variant = "npm"
	status.Available = true
	status.Source = "bundled"

	fields := marshalFields(t, status)
	for _, key := range []string{"shadowedPaths", "configPaths", "notes"} {
		requireEmptyArray(t, fields, key)
	}
	if fields["drift"] != nil {
		t.Fatalf("expected nullable drift to serialize as null, got %#v", fields["drift"])
	}
	for _, key := range []string{"conflictMessage", "prefix", "prefixSource", "home", "outdatedError"} {
		if _, ok := fields[key]; ok {
			t.Fatalf("expected omitted optional string %q", key)
		}
	}
	if fields["globalBinPathState"] != GlobalBinPathAbsent {
		t.Fatalf("expected default globalBinPathState %q, got %#v", GlobalBinPathAbsent, fields["globalBinPathState"])
	}

	status.Drift = &PackageManagerDriftInfo{ManagerID: "npm", HasDrift: true}
	fields = marshalFields(t, status)
	drift, ok := fields["drift"].(map[string]interface{})
	if !ok || drift["managerId"] != "npm" || drift["hasDrift"] != true {
		t.Fatalf("unexpected drift JSON: %#v", fields["drift"])
	}
}

func TestPackageManagerToolStatusJSONShape(t *testing.T) {
	tool := NewPackageManagerToolStatus()
	tool.Managers = append(tool.Managers, NewPackageManagerStatus())

	fields := marshalFields(t, tool)
	for _, key := range []string{"managers", "conflicts", "stalePathEntries"} {
		value, ok := fields[key]
		if !ok {
			t.Fatalf("expected key %q", key)
		}
		if _, ok := value.([]interface{}); !ok {
			t.Fatalf("expected %q to be an array, got %#v", key, value)
		}
	}
	corepack, ok := fields["corepack"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected corepack object, got %#v", fields["corepack"])
	}
	if _, ok := corepack["managedManagers"].([]interface{}); !ok {
		t.Fatalf("expected managedManagers array, got %#v", corepack["managedManagers"])
	}
	if _, ok := corepack["notes"].([]interface{}); !ok {
		t.Fatalf("expected corepack notes array, got %#v", corepack["notes"])
	}
}

func TestPackageManagerSettingsAndGlobalPackageJSONShape(t *testing.T) {
	snapshot := NewPackageManagerSettingsSnapshot()
	snapshot.Curated = append(snapshot.Curated, NewPackageManagerSettingEntry())
	snapshot.Entries = append(snapshot.Entries, NewPackageManagerSettingEntry())

	fields := marshalFields(t, snapshot)
	for _, key := range []string{"configPaths", "curated", "entries", "notes"} {
		value, ok := fields[key]
		if !ok {
			t.Fatalf("expected key %q", key)
		}
		if _, ok := value.([]interface{}); !ok {
			t.Fatalf("expected %q to be an array, got %#v", key, value)
		}
	}
	entries := fields["entries"].([]interface{})
	entry, ok := entries[0].(map[string]interface{})
	if !ok {
		t.Fatalf("expected entry object, got %#v", entries[0])
	}
	if _, ok := entry["presets"].([]interface{}); !ok {
		t.Fatalf("expected presets array, got %#v", entry["presets"])
	}

	pkg := NewGlobalPackage()
	fields = marshalFields(t, pkg)
	requireEmptyArray(t, fields, "binaries")
	for _, key := range []string{"latest", "description", "homepage", "license", "enginesNode", "path"} {
		if _, ok := fields[key]; ok {
			t.Fatalf("expected omitted optional package string %q", key)
		}
	}
}

func TestPackageManagerOperationAndCleanupJSONShape(t *testing.T) {
	op := NewPackageManagerOperationResult()
	op.ManagerID = "pnpm"
	op.Action = "install"

	fields := marshalFields(t, op)
	for _, key := range []string{"succeeded", "failed", "skipped", "notes"} {
		requireEmptyArray(t, fields, key)
	}
	if fields["snapshot"] != nil {
		t.Fatalf("expected nullable snapshot to serialize as null, got %#v", fields["snapshot"])
	}
	if _, ok := fields["error"]; ok {
		t.Fatal("expected empty operation error to be omitted")
	}

	cleanup := NewPackageManagerCleanupResult()
	fields = marshalFields(t, cleanup)
	for _, key := range []string{"preservedPathEntries", "skipped", "deletedPaths"} {
		requireEmptyArray(t, fields, key)
	}
}

func TestPkgmanStateJSONShape(t *testing.T) {
	state := NewPkgmanState()
	state.Managers["npm"] = NewPkgmanManagerState()

	fields := marshalFields(t, state)
	managers, ok := fields["managers"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected managers object, got %#v", fields["managers"])
	}
	npm, ok := managers["npm"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected npm state object, got %#v", managers["npm"])
	}
	if _, ok := npm["ownedPathEntries"].([]interface{}); !ok {
		t.Fatalf("expected ownedPathEntries array, got %#v", npm["ownedPathEntries"])
	}
	corepack, ok := fields["corepack"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected corepack object, got %#v", fields["corepack"])
	}
	if _, ok := corepack["provisioned"].(map[string]interface{}); !ok {
		t.Fatalf("expected provisioned object, got %#v", corepack["provisioned"])
	}
}

func TestPackageManagerSkipCodeConstants(t *testing.T) {
	codes := []string{
		PackageManagerSkipReservedPackage,
		PackageManagerSkipManagerNotInstalled,
		PackageManagerSkipUnsupportedByManager,
		PackageManagerSkipDependencyUnsatisfied,
		PackageManagerSkipNotRemovable,
		PackageManagerSkipUnknown,
	}
	want := []string{
		"reserved-package",
		"manager-not-installed",
		"unsupported-by-manager",
		"dependency-unsatisfied",
		"not-removable",
		"unknown",
	}
	for i := range want {
		if codes[i] != want[i] {
			t.Fatalf("skip code %d = %q, want %q", i, codes[i], want[i])
		}
	}
}
