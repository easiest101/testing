package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
	"github.com/user/testframework/runner"
)

func main() {
	// Parse command line flags
	configFile := flag.String("f", "tests/default.yaml", "Test config file")
	stages := flag.String("s", "", "Stages to run (comma-separated, or 'all')")
	name := flag.String("n", "", "Run name (used for log file, defaults to timestamp)")
	headlessFlag := flag.Bool("headless", false, "Run browser in headless mode (overrides config)")
	headlessFlagSet := false
	listStages := flag.Bool("list", false, "List available stages in config")

	flag.Parse()

	// Check if headless flag was explicitly set
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "headless" {
			headlessFlagSet = true
		}
	})

	// Load .env file if exists
	_ = godotenv.Load()

	// Load config
	config, err := runner.LoadConfig(*configFile)
	if err != nil {
		logrus.Fatalf("Failed to load config: %v", err)
	}

	// Determine stages to run
	var stageNames []string
	if *stages != "" {
		// CLI overrides config file
		if *stages == "all" {
			stageNames = config.GetStagesToRun()
		} else {
			stageNames = parseStages(*stages)
		}
	} else {
		// Use config file settings
		stageNames = config.GetStagesToRun()
	}

	// List stages if requested
	if *listStages {
		fmt.Println("Available stages:")
		for name, stage := range config.Stages {
			ignoreStr := ""
			if stage.Ignore {
				ignoreStr = " (ignored)"
			}
			desc := stage.Description
			if desc == "" {
				desc = "no description"
			}
			fmt.Printf("  - %s%s: %s\n", name, ignoreStr, desc)
		}
		return
	}

	// Generate run name - always include timestamp for unique screenshots
	timestamp := time.Now().Format("2006-01-02_15-04-05")
	runName := *name
	if runName == "" {
		runName = timestamp
	} else {
		runName = runName + "_" + timestamp
	}
	// runName is used for folder names
	fullRunName := runName

	// Ensure completed directory exists
	if err := os.MkdirAll("completed", 0755); err != nil {
		logrus.Fatalf("Failed to create completed directory: %v", err)
	}

	// Create log file
	logFileName := fmt.Sprintf("completed/%s_%s.log", runName, time.Now().Format("2006-01-02_15-04-05"))
	logFile, err := os.Create(logFileName)
	if err != nil {
		logrus.Fatalf("Failed to create log file: %v", err)
	}
	defer logFile.Close()

	// Create logger
	logger := runner.NewLogger(runName, logFile)

	// Print header
	logger.Log("========================================")
	logger.Log("🚀 Starting test run: %s", runName)
	logger.Log("========================================")
	logger.Log("📁 Config: %s", *configFile)
	logger.Log("🌐 Base URL: %s", config.Settings.BaseURL)

	// Determine headless mode: CLI flag overrides config if explicitly set
	headlessValue := config.Settings.Headless
	if headlessFlagSet {
		headlessValue = *headlessFlag
	}

	// Setup browser
	browser, page, err := runner.SetupBrowser(config, &headlessValue)
	if err != nil {
		logger.Log("❌ Failed to setup browser: %v", err)
		logrus.Fatalf("Failed to setup browser: %v", err)
	}
	defer browser.Close()

	// Create executor
	executor := runner.NewExecutor(config, browser, page, logger, runName, fullRunName)

	// Run stages
	err = executor.Run(stageNames)
	if err != nil {
		logger.Log("❌ Test run failed: %v", err)
		logrus.Fatalf("Test run failed: %v", err)
	}

	// Keep browser open for a few seconds if configured (useful for non-headless mode)
	if config.Settings.KeepOpenSeconds > 0 && !headlessValue {
		logger.Log("⏳ Keeping browser open for %d seconds...", config.Settings.KeepOpenSeconds)
		time.Sleep(time.Duration(config.Settings.KeepOpenSeconds) * time.Second)
	}

	logrus.Info("Log file saved to: ", logFileName)
}

func parseStages(stagesStr string) []string {
	var stages []string
	for _, s := range splitAndTrim(stagesStr, ",") {
		if s != "" {
			stages = append(stages, s)
		}
	}
	return stages
}

func splitAndTrim(s, sep string) []string {
	parts := make([]string, 0)
	for _, p := range split(s, sep) {
		trimmed := trim(p)
		parts = append(parts, trimmed)
	}
	return parts
}

func split(s, sep string) []string {
	if s == "" {
		return nil
	}
	var result []string
	start := 0
	for i := 0; i <= len(s)-len(sep); i++ {
		if s[i:i+len(sep)] == sep {
			result = append(result, s[start:i])
			start = i + len(sep)
			i += len(sep) - 1
		}
	}
	result = append(result, s[start:])
	return result
}

func trim(s string) string {
	start := 0
	end := len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t' || s[start] == '\n' || s[start] == '\r') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t' || s[end-1] == '\n' || s[end-1] == '\r') {
		end--
	}
	return s[start:end]
}
