package main

import (
	"fmt"
	"log/slog"
	"regexp"
	"time"

	"helm.sh/helm/v3/pkg/action"
	"helm.sh/helm/v3/pkg/cli"
)

// ReleaseInfo holds information about a Helm release on k8s
type ReleaseInfo struct {
	Namespace    string
	Name         string
	Chart        string
	ChartVersion string
	AppVersion   string
	Status       string
	Labels       map[string]string // TODO: not available from SDK?
	Description  string
	LastDeployed time.Time
}

func (r ReleaseInfo) Identifier() string {
	return r.Namespace + "/" + r.Name
}

func (r ReleaseInfo) GetGetAHHelmIDFromDescription() (AHHelmID, bool) {
	if r.Description == "" {
		return AHHelmID{}, false
	}
	re := regexp.MustCompile(`AHID=([a-zA-Z0-9\-]+/[a-zA-Z0-9\-]+)`)
	matches := re.FindStringSubmatch(r.Description)
	if len(matches) < 2 {
		return AHHelmID{}, false
	}
	ah, err := AHHelmIDFromString(matches[1])
	if err != nil {
		return AHHelmID{}, false
	}
	return ah, true
}

func GetReleases() ([]ReleaseInfo, error) {
	settings := cli.New()

	cfg := new(action.Configuration)
	if err := cfg.Init(
		settings.RESTClientGetter(),
		"",
		"secret",
		func(format string, v ...interface{}) {},
	); err != nil {
		return nil, err
	}

	list := action.NewList(cfg)
	list.All = true
	list.AllNamespaces = true

	releases, err := list.Run()
	if err != nil {
		return nil, err
	}

	out := make([]ReleaseInfo, 0, len(releases))
	slog.Debug(fmt.Sprintf("Received %d Helm releases", len(releases)))
	for _, r := range releases {
		slog.Debug(fmt.Sprintf("Processing release: %s/%s", r.Namespace, r.Name))
		out = append(out, ReleaseInfo{
			Namespace:    r.Namespace,
			Name:         r.Name,
			Chart:        r.Chart.Metadata.Name,
			ChartVersion: r.Chart.Metadata.Version,
			AppVersion:   r.Chart.Metadata.AppVersion,
			Status:       r.Info.Status.String(),
			Labels:       map[string]string{}, // TODO: not available from SDK?
			Description:  r.Info.Description,
			LastDeployed: r.Info.LastDeployed.Time,
		})
	}

	return out, nil
}
