package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"
)

var logLevel = new(slog.LevelVar)

func main() {
	logLevel.Set(slog.LevelInfo)
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: logLevel,
	}))
	slog.SetDefault(logger)
	slog.Info(fmt.Sprintf("HelmUpgradeHelper version %s", VERSION))

	outputFormat := flag.String("output", "table", "Output format: table, discovery")
	configPath := flag.String("config", "~/.config/huh/config.yaml", "Path to the config file")
	flag.Parse()

	config, err := LoadConfig(*configPath)
	if err != nil {
		slog.Error(fmt.Sprintf("Failed to load config: %v", err))
		os.Exit(1)
	}
	slog.Debug("Loaded configuration")

	switch config.LogLevel {
	case "debug":
		logLevel.Set(slog.LevelDebug)
	case "info":
		logLevel.Set(slog.LevelInfo)
	case "warn":
		logLevel.Set(slog.LevelWarn)
	case "error":
		logLevel.Set(slog.LevelError)
	default:
		logLevel.Set(slog.LevelInfo)
	}

	slog.Debug("Starting to get Helm releases")
	releases, err := GetReleases()
	if err != nil {
		slog.Error(fmt.Sprintf("Failed to get releases: %v", err))
		os.Exit(1)
	}
	slog.Info(fmt.Sprintf("Retrieved %d Helm releases", len(releases)))

	entries, err := PrepareHelmEntries(releases, config)
	if err != nil {
		slog.Error(fmt.Sprintf("Failed to prepare Helm entries: %v", err))
		os.Exit(1)
	}
	slog.Info(fmt.Sprintf("Checked %d Helm charts", len(entries)))

	switch *outputFormat {
	case "table":
		out, err := GetTable(entries, config)
		if err != nil {
			slog.Error(fmt.Sprintf("Failed to get table: %v", err))
			os.Exit(1)
		}
		fmt.Println(out)
	case "discovery":
		err = PrintDiscovery(entries)
	default:
		panic("Unknown output format: " + *outputFormat)
	}
}
