package runner

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config represents the test configuration from YAML
type Config struct {
	Version   string           `yaml:"version"`
	Settings  Settings         `yaml:"settings"`
	Stages    map[string]Stage `yaml:"stages"`
	Execution Execution        `yaml:"execution"`
}

// Settings contains global test settings
type Settings struct {
	BaseURL          string   `yaml:"base_url"`
	Headless         bool     `yaml:"headless"`
	Timeout          int      `yaml:"timeout"`
	SlowMo           int      `yaml:"slow_mo"`
	ScreenshotOnFail bool     `yaml:"screenshot_on_fail"`
	VideoOnFail      bool     `yaml:"video_on_fail"`
	Viewport         Viewport `yaml:"viewport"`
	KeepOpenSeconds  int      `yaml:"keep_open_seconds"`
}

// Viewport defines browser viewport dimensions
type Viewport struct {
	Width  int `yaml:"width"`
	Height int `yaml:"height"`
}

// Stage represents a named group of test steps
type Stage struct {
	Description string   `yaml:"description"`
	Ignore      bool     `yaml:"ignore"`
	Requires    []string `yaml:"requires"`
	Steps       []Step   `yaml:"steps"`
}

// Step represents a single action in a stage
type Step struct {
	Action         string `yaml:"action"`
	URL            string `yaml:"url"`
	Selector       string `yaml:"selector"`
	Value          string `yaml:"value"`
	WaitAfter      int    `yaml:"wait_after"`
	WaitBefore     int    `yaml:"wait_before"`
	Timeout        int    `yaml:"timeout"`
	Contains       string `yaml:"contains"`
	Index          int    `yaml:"index"`
	Script         string `yaml:"script"`
	X              int    `yaml:"x"`
	Y              int    `yaml:"y"`
	Path           string `yaml:"path"`
	IfEnv          string `yaml:"if_env"`
	UnlessEnv      string `yaml:"unless_env"`
	Equals         string `yaml:"equals"`
	TakeScreenshot bool   `yaml:"take_screenshot"`
}

// Execution defines which stages to run
type Execution struct {
	RunStages []string          `yaml:"run_stages"`
	Env       map[string]string `yaml:"env"`
}

// LoadConfig parses a YAML config file
func LoadConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}

	// Set defaults
	if config.Settings.Timeout == 0 {
		config.Settings.Timeout = 30000
	}
	if config.Settings.Viewport.Width == 0 {
		config.Settings.Viewport.Width = 1920
	}
	if config.Settings.Viewport.Height == 0 {
		config.Settings.Viewport.Height = 1080
	}
	// Default headless to true if not specified
	// (Go's zero value for bool is false, so we need to track if it was explicitly set)

	return &config, nil
}

// GetStagesToRun returns the list of stage names to execute
func (c *Config) GetStagesToRun() []string {
	if len(c.Execution.RunStages) == 0 {
		// Default: run all stages that aren't ignored
		var stages []string
		for name, stage := range c.Stages {
			if !stage.Ignore {
				stages = append(stages, name)
			}
		}
		return stages
	}

	if len(c.Execution.RunStages) == 1 && c.Execution.RunStages[0] == "all" {
		var stages []string
		for name, stage := range c.Stages {
			if !stage.Ignore {
				stages = append(stages, name)
			}
		}
		return stages
	}

	return c.Execution.RunStages
}
