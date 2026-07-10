package main

import (
	"bytes"
	"fmt"
	"slices"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/renderer"
)

func PrintDiscovery(entries []HelmEntry) error {
	fmt.Printf("---\n")
	fmt.Printf("# HUH Auto-Discovery\n")
	fmt.Printf("known:\n")
	for _, e := range entries {
		if e.Config.IsIgnored {
			continue
		}
		if e.Config.IsKnown {
			fmt.Printf("  \"%s\": \"%s\"\n", e.Release.Identifier(), e.Config.AHHelmID)
		} else {
			fmt.Printf("  \"%s\": \"CHANGE_ME\"\n", e.Release.Identifier())
		}
	}
	fmt.Printf("ignored:\n")
	for _, e := range entries {
		if e.Config.IsIgnored {
			fmt.Printf("  \"%s\": \"\"\n", e.Release.Identifier())
		}
	}
	return nil
}

func GetTable(entries []HelmEntry, config *AppConfig) (string, error) {
	output := ""
	if config.ReportSettings.ShowHeader {
		output += config.ReportSettings.HeaderText + "\n\n"
	}
	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithRenderer(renderer.NewMarkdown()),
	)
	header := []string{
		"Namespace", "Release", "Chart", "Live Version", "Latest Version", "Chart Updated", "ToDo",
	}
	if config.ReportSettings.ShowActionColumns {
		header = append(header, "Upgrade Date", "Notes")
	}
	table.Header(header)

	slices.SortFunc(entries, func(a, b HelmEntry) int {
		return a.Actions.Priority - b.Actions.Priority
	})

	for _, e := range entries {
		if e.Config.IsIgnored {
			continue
		}
		if !config.ReportSettings.ShowUnknown && !e.Config.IsKnown {
			continue
		}

		chartName := "---"
		if e.Config.IsKnown {
			chartName = e.Config.AHHelmID.String()
			if config.ReportSettings.ShowLinks && e.Config.IsKnown {
				chartName = e.Config.AHHelmID.MarkdownLink()
			}
		}

		formattedDate := "---"
		if e.Config.IsKnown && !e.Chart.LastUpdatedTime().IsZero() {
			formattedDate = e.Chart.LastUpdatedTime().Format("2006-01-02")
			// TODO: add different formats + config
		}

		actions := "❓"
		if e.Config.IsKnown {
			actions = e.Actions.String()
		}

		columns := []string{
			e.Release.Namespace,
			e.Release.Name,
			chartName,
			e.Release.ChartVersion,
			e.Chart.Version,
			formattedDate,
			actions,
		}

		if config.ReportSettings.ShowActionColumns {
			columns = append(columns, "", "")
		}

		table.Append(columns)
	}

	table.Render()
	output += buf.String()
	return output, nil
}
