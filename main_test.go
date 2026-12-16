package main

import (
	"errors"
	"strings"
	"testing"

	"yawps/pkg/platform"
	"yawps/pkg/tools/pkgman"
)

func TestRegistryStartupIncludesNodeAndPkgman(t *testing.T) {
	paths := platform.NewPaths(t.TempDir())
	env := platform.NewEnvManager(platform.NewMemoryEnvStore())
	junctions := platform.NewDefaultJunctionOps()
	ws := buildWorkspace(paths, env, junctions)

	for _, id := range []string{"php", "go", "node"} {
		if _, err := ws.reg.GetEngine(id); err != nil {
			t.Fatalf("expected %s engine registered: %v", id, err)
		}
	}
	for _, id := range []string{"composer", "pkgman"} {
		if _, err := ws.reg.GetTool(id); err != nil {
			t.Fatalf("expected %s tool registered: %v", id, err)
		}
	}
	if _, err := ws.reg.GetEngine("node"); err != nil {
		t.Fatal("expected node engine registered")
	}
	if got, err := ws.reg.GetEngine("node"); err != nil || got != ws.node {
		t.Fatalf("expected registered Node engine instance, got %+v err=%v", got, err)
	}
	if got, err := ws.reg.GetTool("pkgman"); err != nil || got != ws.pkgmanTool {
		t.Fatalf("expected registered pkgman tool instance, got %+v err=%v", got, err)
	}
	if ws.pkgmanTool.DependsOnEngine() != "node" {
		t.Fatalf("expected pkgman dependency on node, got %q", ws.pkgmanTool.DependsOnEngine())
	}

	// Seed an active Node installation and prove pkgman resolves the dependency
	// through the registered registry rather than a re-created one.
	seedAppNode(t, paths)
	fake := &appPkgmanFake{}
	fake.fn = func(spec pkgman.CommandSpec) pkgman.CommandResult {
		line := strings.ToLower(spec.Name + " " + strings.Join(spec.Args, " "))
		switch {
		case strings.Contains(line, "ls -g --json"):
			return pkgman.CommandResult{Stdout: `{"dependencies":{}}`}
		case strings.Contains(line, "outdated -g --json"):
			return pkgman.CommandResult{Stdout: `{}`}
		default:
			return pkgman.CommandResult{}
		}
	}
	ws.pkgmanTool.SetCommandRunnersForTesting(fake.Run, fake.Run)
	ws.pkgmanTool.SetStreamRunnersForTesting(fake.Stream, fake.Stream)
	ws.pkgmanTool.SetLookPathForTesting(func(string) (string, error) { return "", errors.New("missing") })
	ws.pkgmanTool.SetLookupEnvForTesting(func(string) (string, bool) { return "", false })
	ws.pkgmanTool.SetUserHomeDirForTesting(func() (string, error) { return t.TempDir(), nil })
	ok, current, message := ws.reg.CheckDependency("node")
	if !ok || current == nil {
		t.Fatalf("expected registered Node dependency to resolve: ok=%v current=%+v message=%q", ok, current, message)
	}
	status, err := ws.pkgmanTool.GetStatus()
	if err != nil || !status.DependencySatisfied {
		t.Fatalf("expected pkgman status dependency satisfied through registry, got %+v err=%v", status, err)
	}
}
