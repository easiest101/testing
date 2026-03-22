package runner

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/sirupsen/logrus"
)

// Logger handles both file and console logging
type Logger struct {
	logFile *os.File
	name    string
}

// NewLogger creates a new logger
func NewLogger(name string, logFile *os.File) *Logger {
	return &Logger{
		name:    name,
		logFile: logFile,
	}
}

// Log writes a message to both console and file
func (l *Logger) Log(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)

	// Console output with colors
	logrus.Infof(msg)

	// File output
	if l.logFile != nil {
		timestamp := time.Now().Format("2006-01-02 15:04:05")
		_, _ = fmt.Fprintf(l.logFile, "[%s] %s\n", timestamp, msg)
	}
}

// LogStep logs a step action
func (l *Logger) LogStep(format string, args ...interface{}) {
	msg := fmt.Sprintf("  → "+format, args...)
	logrus.Info(msg)

	if l.logFile != nil {
		timestamp := time.Now().Format("2006-01-02 15:04:05")
		_, _ = fmt.Fprintf(l.logFile, "[%s] %s\n", timestamp, msg)
	}
}

// Executor runs the test stages
type Executor struct {
	config      *Config
	browser     *rod.Browser
	page        *rod.Page
	logger      *Logger
	runName     string
	fullRunName string
}

// NewExecutor creates a new test executor
func NewExecutor(config *Config, browser *rod.Browser, page *rod.Page, logger *Logger, runName, fullRunName string) *Executor {
	return &Executor{
		config:      config,
		browser:     browser,
		page:        page,
		logger:      logger,
		runName:     runName,
		fullRunName: fullRunName,
	}
}

// Run executes all stages
func (e *Executor) Run(stageNames []string) error {
	executor := NewActionExecutor(e.page, e.config.Settings.BaseURL)

	// Initialize global variables once at the start
	stageVariables := make(map[string]string)
	if e.config.StageVariables != nil {
		e.logger.Log("📝 Initializing global variables:")
		for varName, variable := range e.config.StageVariables {
			stageVariables[varName] = ResolveVariable(variable)
			e.logger.Log("  ${%s} = %s", varName, stageVariables[varName])
		}
	}
	executor.SetVariables(stageVariables)

	totalStages := len(stageNames)
	totalDuration := time.Duration(0)
	allPassed := true

	for i, stageName := range stageNames {
		stage, exists := e.config.Stages[stageName]
		if !exists {
			return fmt.Errorf("stage not found: %s", stageName)
		}

		if stage.Ignore {
			e.logger.Log("[%d/%d] Stage %s ................. SKIPPED (marked ignore)", i+1, totalStages, stageName)
			continue
		}

		// Log stage start
		e.logger.Log("[%d/%d] Stage %s ................. STARTED", i+1, totalStages, stageName)

		startTime := time.Now()

		// Execute each step in the stage
		for stepIndex, step := range stage.Steps {
			e.logger.LogStep("%s %s", step.Action, e.formatStepDetails(step))

			err := executor.ExecuteStep(step)
			if err != nil {
				allPassed = false
				_ = time.Since(startTime)
				e.logger.Log("[%d/%d] Stage %s ................. ❌ FAILED (%v)", i+1, totalStages, stageName, err)

				// Take screenshot on failure if enabled
				if e.config.Settings.ScreenshotOnFail {
					screenshotPath := fmt.Sprintf("completed/%s_%s_fail.png", stageName, time.Now().Format("2006-01-02_15-04-05"))
					_, _ = e.page.Screenshot(true, nil)
					logrus.Infof("Screenshot saved to: %s", screenshotPath)
				}

				return fmt.Errorf("stage %s failed at step %s: %w", stageName, step.Action, err)
			}

			// Take screenshot if requested in step
			if step.TakeScreenshot {
				screenshotDir := fmt.Sprintf("screenshots/%s", e.fullRunName)
				// Ensure screenshots directory exists
				if err := os.MkdirAll(screenshotDir, 0755); err != nil {
					logrus.Warnf("Failed to create screenshots directory: %v", err)
				} else {
					screenshotPath := fmt.Sprintf("screenshots/%s/%s_step%d_%s.png", e.fullRunName, stageName, stepIndex+1, time.Now().Format("2006-01-02_15-04-05"))
					img, err := e.page.Screenshot(true, nil)
					if err != nil {
						logrus.Warnf("Failed to take screenshot: %v", err)
					} else {
						err = os.WriteFile(screenshotPath, img, 0644)
						if err != nil {
							logrus.Warnf("Failed to save screenshot: %v", err)
						} else {
							logrus.Infof("📸 Screenshot saved: %s", screenshotPath)
						}
					}
				}
			}
		}

		duration := time.Since(startTime)
		totalDuration += duration
		e.logger.Log("[%d/%d] Stage %s ................. ✅ PASSED (%s)", i+1, totalStages, stageName, duration.Round(time.Millisecond))
	}

	if allPassed {
		e.logger.Log("=========================================")
		e.logger.Log("✅ ALL STAGES PASSED (%s)", totalDuration.Round(time.Millisecond))
		e.logger.Log("=========================================")
	}

	return nil
}

func (e *Executor) formatStepDetails(step Step) string {
	var details []string

	switch step.Action {
	case "navigate":
		details = append(details, step.URL)
	case "click", "hover", "check", "uncheck":
		details = append(details, step.Selector)
	case "input", "type":
		details = append(details, fmt.Sprintf("%s = %s", step.Selector, step.Value))
	case "select":
		if step.Index > 0 {
			details = append(details, fmt.Sprintf("%s index=%d", step.Selector, step.Index))
		} else {
			details = append(details, fmt.Sprintf("%s = %s", step.Selector, step.Value))
		}
	case "wait_selector", "wait_hidden":
		details = append(details, fmt.Sprintf("%s (timeout=%dms)", step.Selector, step.Timeout))
	case "wait":
		details = append(details, fmt.Sprintf("%dms", step.Timeout))
	case "assert_visible", "assert_text":
		details = append(details, step.Selector)
	case "assert_url":
		details = append(details, fmt.Sprintf("contains: %s", step.Contains))
	case "screenshot":
		details = append(details, step.Path)
	case "evaluate":
		details = append(details, fmt.Sprintf("js: %s", strings.Split(step.Script, "\n")[0]))
	case "scroll":
		if step.Selector != "" {
			details = append(details, step.Selector)
		} else {
			details = append(details, fmt.Sprintf("x=%d, y=%d", step.X, step.Y))
		}
	}

	return strings.Join(details, ", ")
}

// SetupBrowser creates and configures the browser
func SetupBrowser(config *Config, headless *bool) (*rod.Browser, *rod.Page, error) {
	// Determine headless mode
	isHeadless := config.Settings.Headless
	if headless != nil {
		isHeadless = *headless
	}

	// Create browser launcher
	l := launcher.New()

	if isHeadless {
		l = l.Headless(true)
	} else {
		l = l.Headless(false) // Explicitly show browser
	}

	// Launch browser
	url, err := l.Launch()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to launch browser: %w", err)
	}

	browser := rod.New().ControlURL(url)

	// Connect to browser
	if err := browser.Connect(); err != nil {
		return nil, nil, fmt.Errorf("failed to connect to browser: %w", err)
	}

	// Create new page
	page := browser.MustPage()

	// Set default timeout
	page.Timeout(time.Duration(config.Settings.Timeout) * time.Millisecond)

	_ = url // Use url if needed for debugging

	return browser, page, nil
}
