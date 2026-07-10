package main

import (
	"time"

	"github.com/Masterminds/semver/v3"
)

type UpgradeAction int

const (
	NoUpgradeRequired UpgradeAction = iota
	MajorUpgradeRequired
	MinorUpgradeRequired
	PatchUpgradeRequired
	OtherVersionMismatch
)

// ActionsNeeded holds computed actions needed
type ActionsNeeded struct {
	Upgrade        UpgradeAction
	SecurityFix    bool
	ChartAgeDays   int
	ReplaceBitnami bool

	Priority int
}

func (a ActionsNeeded) String() string {
	out := ""

	switch a.Upgrade {
	case MajorUpgradeRequired:
		out += "⬆️⬆️⬆️"
	case MinorUpgradeRequired:
		out += "⬆️⬆️"
	case PatchUpgradeRequired:
		out += "⬆️"
	case OtherVersionMismatch:
		out += "⬅️"
	}
	if a.SecurityFix {
		out += "🛡️"
	}
	if a.ReplaceBitnami {
		out += "💰"
	}

	if out == "" {
		out = "✅"
	}

	return out
}

// HelmEntry holds information about Helm release, linked AH package and other metadata
type HelmEntry struct {
	Release ReleaseInfo
	Config  HelmEntryConfig
	Chart   AHHelmResponse
	Actions ActionsNeeded
}

func (e *HelmEntry) CalculateActionsNeeded() {
	if e.Release.ChartVersion == e.Chart.Version {
		e.Actions.Upgrade = NoUpgradeRequired
		e.Actions.Priority = 100
	} else {
		releaseVersion := e.Release.ChartVersion
		if len(releaseVersion) > 0 && releaseVersion[0] == 'v' {
			releaseVersion = releaseVersion[1:]
		}
		chartVersion := e.Chart.Version
		if len(chartVersion) > 0 && chartVersion[0] == 'v' {
			chartVersion = chartVersion[1:]
		}

		liveVersion, errLive := semver.NewVersion(releaseVersion)
		latestVersion, errLatest := semver.NewVersion(chartVersion)

		if errLive != nil || errLatest != nil {
			e.Actions.Upgrade = OtherVersionMismatch
			e.Actions.Priority = 40
		} else {
			if liveVersion.Major() < latestVersion.Major() {
				e.Actions.Upgrade = MajorUpgradeRequired
				e.Actions.Priority = 10
			} else if liveVersion.Minor() < latestVersion.Minor() {
				e.Actions.Upgrade = MinorUpgradeRequired
				e.Actions.Priority = 20
			} else if liveVersion.Patch() < latestVersion.Patch() {
				e.Actions.Upgrade = PatchUpgradeRequired
				e.Actions.Priority = 30
			} else {
				e.Actions.Upgrade = OtherVersionMismatch
				e.Actions.Priority = 40
			}
		}
	}

	e.Actions.SecurityFix = e.Chart.ContainsSecurityUpdates
	if e.Actions.SecurityFix {
		e.Actions.Priority = 5
	}
	e.Actions.ChartAgeDays = int(time.Since(e.Chart.LastUpdatedTime()).Hours() / 24)
	e.Actions.ReplaceBitnami = e.Config.AHHelmID.Org == "bitnami"
	if e.Actions.ReplaceBitnami {
		e.Actions.Priority = 0
	}
}
