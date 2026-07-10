package main

import (
	"fmt"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/mitchellh/go-homedir"
)

const (
	ENV_CONFIG_PATH     = "HUH_CONFIG"
	DEFAULT_CONFIG_PATH = "~/.config/huh/config.yaml"
)

// HelmEntryConfig holds information about single Helm release
type HelmEntryConfig struct {
	IsKnown   bool
	IsIgnored bool

	AHHelmID AHHelmID
}

type AppConfig struct {
	LogLevel string `yaml:"logLevel" env:"LOG_LEVEL" env-default:"info"`

	// Known holds known Helm releases, with their AH Helm ID
	Known map[string]string `yaml:"known"`

	// Ignored holds ignored Helm releases, with any string value (for future use)
	Ignored map[string]string `yaml:"ignored"`

	// ChartAgeWarningDays is the number of days after which a chart is marked as potentialy obsolete.
	ChartAgeWarningDays int `yaml:"chartAgeWarningDays" env:"CHART_AGE_WARNING_DAYS" env-default:"180"`

	// ReleaseGracePeriodDays is the number of days for which a release is not considered for upgrade after last upgrade.
	ReleaseGracePeriodDays int `yaml:"releaseGracePeriodDays" env:"RELEASE_GRACE_PERIOD_DAYS" env-default:"0"`

	// ReportSettings holds settings for report generation
	ReportSettings struct {
		// ShowHeader indicates whether to prepend header in the report
		ShowHeader bool `yaml:"showHeader" env:"SHOW_HEADER" env-default:"true"`

		// HeaderText is the text to prepend in the report, if ShowHeader is true
		HeaderText string `yaml:"headerText" env:"HEADER_TEXT" env-default:"## HUH Report"`

		// ShowOnlyActionable indicates whether to show only actionable releases in the report
		ShowOnlyActionable bool `yaml:"showOnlyActionable" env:"SHOW_ONLY_ACTIONABLE" env-default:"false"`

		// ShowUnknown indicates whether to print unknown releases in the report
		ShowUnknown bool `yaml:"showUnknown" env:"PRINT_UNKNOWN" env-default:"false"`

		// ShowLinks indicates whether to format chart names as Markdown links in the report
		ShowLinks bool `yaml:"showLinks" env:"SHOW_LINKS" env-default:"true"`

		// ShowActionColumns indicates whether to add empty action columns to the report, for manual logging of actions executed
		ShowActionColumns bool `yaml:"showActionColumns" env:"SHOW_ACTION_COLUMNS" env-default:"true"`
	} `yaml:"report" env-prefix:"REPORT_"`
}

func LoadConfig(cfgPath string) (*AppConfig, error) {
	if os.Getenv(ENV_CONFIG_PATH) != "" {
		cfgPath = os.Getenv(ENV_CONFIG_PATH)
	} else if cfgPath == "" {
		cfgPath = DEFAULT_CONFIG_PATH
	}
	path, err := homedir.Expand(cfgPath)
	if err != nil {
		return nil, err
	}
	var cfg AppConfig
	if err := cleanenv.ReadConfig(path, &cfg); err != nil {
		fmt.Printf("Failed to load config from %s: %v\n", path, err)
		err = cleanenv.ReadEnv(&cfg)
		return &cfg, err
	}
	return &cfg, nil
}

func (cfg *AppConfig) GetEntriesMap() map[string]HelmEntryConfig {
	entries := make(map[string]HelmEntryConfig)
	for id, ahID := range cfg.Known {
		ahHelmID, err := AHHelmIDFromString(ahID)
		if err != nil {
			panic(err)
		}
		entries[id] = HelmEntryConfig{
			IsKnown:   true,
			IsIgnored: false,
			AHHelmID:  ahHelmID,
		}
	}
	for id := range cfg.Ignored {
		if _, ok := entries[id]; ok {
			// ignore
		}
		entries[id] = HelmEntryConfig{
			IsKnown:   false,
			IsIgnored: true,
		}
	}
	return entries
}
