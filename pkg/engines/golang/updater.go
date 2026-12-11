package golang

import (
	"fmt"
	"strings"

	"yawps/pkg/platform"
	"yawps/pkg/runtime"
)

func (e *Engine) CheckUpdates() ([]runtime.UpdateItem, error) {
	installed := e.ListInstalled()
	if len(installed) == 0 {
		return []runtime.UpdateItem{}, nil
	}

	releases, err := e.FetchRemote()
	if err != nil {
		return nil, err
	}

	updates := make([]runtime.UpdateItem, 0)
	for _, inst := range installed {
		branch := extractBranch(inst.Version)

		for _, rel := range releases {
			if !strings.EqualFold(rel.Branch, branch) || !strings.EqualFold(rel.Arch, inst.Arch) {
				continue
			}
			// Stable installations only upgrade to newer stable patch releases;
			// pre-release installations (rc/beta) can upgrade to newer pre-releases or stable on the same branch.
			if strings.EqualFold(inst.Type, "stable") && !strings.EqualFold(rel.Type, "stable") {
				continue
			}
			if CompareGoVersions(rel.Version, inst.Version) > 0 {
				rCopy := rel
				updates = append(updates, runtime.UpdateItem{
					InstalledID:    inst.ID,
					CurrentVersion: inst.Version,
					LatestVersion:  rel.Version,
					Type:           inst.Type,
					Arch:           inst.Arch,
					IsActive:       inst.IsActive,
					Release:        &rCopy,
					HasUpdate:      true,
				})
			}
			break
		}
	}

	return updates, nil
}

func (e *Engine) Update(versionID string, onProgress platform.ProgressCallback) (*runtime.UpdateResult, error) {
	updates, err := e.CheckUpdates()
	if err != nil {
		return nil, err
	}

	trimmed := strings.TrimSpace(versionID)
	var targetUpdate *runtime.UpdateItem
	for _, u := range updates {
		if strings.EqualFold(u.InstalledID, trimmed) ||
			strings.EqualFold(u.CurrentVersion, trimmed) ||
			strings.Contains(strings.ToLower(u.InstalledID), strings.ToLower(trimmed)) {
			uCopy := u
			targetUpdate = &uCopy
			break
		}
	}

	if targetUpdate == nil || targetUpdate.Release == nil {
		installed := e.ListInstalled()
		matched := resolveInstalledMatch(installed, trimmed)
		if matched == nil {
			return nil, fmt.Errorf("Go version '%s' is not installed", versionID)
		}
		if onProgress != nil {
			onProgress(platform.ProgressInfo{
				Stage:   "completed",
				Percent: 100,
				Message: fmt.Sprintf("Go %s is already up to date.", matched.Version),
			})
		}
		return &runtime.UpdateResult{
			Updated:        false,
			Message:        "Already up to date",
			CurrentVersion: matched.Version,
		}, nil
	}

	if onProgress != nil {
		onProgress(platform.ProgressInfo{
			Stage:   "updating",
			Percent: 5,
			Message: fmt.Sprintf("Preparing update %s -> %s...", targetUpdate.CurrentVersion, targetUpdate.LatestVersion),
		})
	}

	scaledProgress := func(p platform.ProgressInfo) {
		if onProgress == nil || p.Stage == "completed" {
			return
		}
		scaled := 10 + (p.Percent * 80 / 100)
		if scaled < 10 {
			scaled = 10
		}
		if scaled > 90 {
			scaled = 90
		}
		p.Percent = scaled
		onProgress(p)
	}

	res, err := e.Install(runtime.InstallOptions{Release: targetUpdate.Release}, scaledProgress)
	if err != nil {
		return nil, err
	}

	switched := false
	newID := targetUpdate.Release.ID
	cur := e.GetCurrent()
	if cur != nil && strings.EqualFold(cur.ID, targetUpdate.InstalledID) {
		if onProgress != nil {
			onProgress(platform.ProgressInfo{
				Stage:   "switching",
				Percent: 98,
				Message: fmt.Sprintf("Switching active Go to %s...", newID),
			})
		}
		if _, err := e.Switch(newID); err != nil {
			return nil, err
		}
		switched = true
	}

	if onProgress != nil {
		onProgress(platform.ProgressInfo{
			Stage:   "completed",
			Percent: 100,
			Message: fmt.Sprintf("Updated Go %s -> %s", targetUpdate.CurrentVersion, targetUpdate.LatestVersion),
		})
	}

	return &runtime.UpdateResult{
		Updated:        true,
		OldVersion:     targetUpdate.CurrentVersion,
		NewVersion:     targetUpdate.LatestVersion,
		Switched:       switched,
		Message:        fmt.Sprintf("Updated Go %s to %s", targetUpdate.CurrentVersion, targetUpdate.LatestVersion),
		CurrentVersion: targetUpdate.LatestVersion,
		TargetDir:      res.TargetDir,
		Release:        targetUpdate.Release,
	}, nil
}
