package dart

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
		branch := dartBranch(inst.Version)
		if branch == "" || strings.EqualFold(inst.Type, "dev") {
			continue
		}
		var best *runtime.ReleaseInfo
		for i := range releases {
			rel := releases[i]
			if rel.Branch != branch ||
				!strings.EqualFold(rel.Type, inst.Type) ||
				!strings.EqualFold(rel.Arch, inst.Arch) {
				continue
			}
			if CompareDartVersions(rel.Version, inst.Version) > 0 {
				relCopy := rel
				best = &relCopy
				break
			}
		}
		if best == nil {
			continue
		}
		updates = append(updates, runtime.UpdateItem{
			InstalledID:    inst.ID,
			CurrentVersion: inst.Version,
			LatestVersion:  best.Version,
			Type:           inst.Type,
			Arch:           inst.Arch,
			IsActive:       inst.IsActive,
			Release:        best,
			HasUpdate:      true,
		})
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
	for _, update := range updates {
		if strings.EqualFold(update.InstalledID, trimmed) ||
			strings.EqualFold(update.CurrentVersion, trimmed) ||
			strings.Contains(strings.ToLower(update.InstalledID), strings.ToLower(trimmed)) {
			updateCopy := update
			targetUpdate = &updateCopy
			break
		}
	}

	if targetUpdate == nil || targetUpdate.Release == nil {
		installed := e.ListInstalled()
		matched := resolveInstalledMatch(installed, trimmed)
		if matched == nil {
			return nil, fmt.Errorf("Dart version '%s' is not installed", versionID)
		}
		if onProgress != nil {
			onProgress(platform.ProgressInfo{
				Stage:   "completed",
				Percent: 100,
				Message: fmt.Sprintf("Dart %s is already up to date.", matched.Version),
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
			Message: fmt.Sprintf("Preparing Dart update %s -> %s...", targetUpdate.CurrentVersion, targetUpdate.LatestVersion),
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
	if current := e.GetCurrent(); current != nil && strings.EqualFold(current.ID, targetUpdate.InstalledID) {
		if onProgress != nil {
			onProgress(platform.ProgressInfo{
				Stage:   "switching",
				Percent: 98,
				Message: fmt.Sprintf("Switching active Dart to %s...", newID),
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
			Message: fmt.Sprintf("Updated Dart %s -> %s", targetUpdate.CurrentVersion, targetUpdate.LatestVersion),
		})
	}

	return &runtime.UpdateResult{
		Updated:        true,
		OldVersion:     targetUpdate.CurrentVersion,
		NewVersion:     targetUpdate.LatestVersion,
		Switched:       switched,
		Message:        fmt.Sprintf("Updated Dart %s to %s", targetUpdate.CurrentVersion, targetUpdate.LatestVersion),
		CurrentVersion: targetUpdate.LatestVersion,
		TargetDir:      res.TargetDir,
		Release:        targetUpdate.Release,
	}, nil
}
