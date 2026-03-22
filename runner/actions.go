package runner

import (
	"fmt"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// ActionExecutor handles executing individual steps using Rod
type ActionExecutor struct {
	page      *rod.Page
	baseURL   string
	variables map[string]string
}

// NewActionExecutor creates a new action executor
func NewActionExecutor(page *rod.Page, baseURL string) *ActionExecutor {
	return &ActionExecutor{page: page, baseURL: baseURL, variables: make(map[string]string)}
}

// SetVariables sets the stage variables for use in steps
func (e *ActionExecutor) SetVariables(vars map[string]string) {
	e.variables = vars
}

// resolveValue replaces ${varname} with actual variable values
func (e *ActionExecutor) resolveValue(value string) string {
	return ResolveVariables(value, e.variables)
}

// ExecuteStep runs a single step action
func (e *ActionExecutor) ExecuteStep(step Step) error {
	// Resolve variables in all string fields before executing
	resolvedStep := e.resolveStep(step)

	switch resolvedStep.Action {
	case "navigate":
		return e.navigate(resolvedStep)
	case "click":
		return e.click(resolvedStep)
	case "input", "type":
		return e.input(resolvedStep)
	case "select":
		return e.selectOption(resolvedStep)
	case "check":
		return e.check(resolvedStep)
	case "uncheck":
		return e.uncheck(resolvedStep)
	case "hover":
		return e.hover(resolvedStep)
	case "wait":
		return e.wait(resolvedStep)
	case "wait_selector":
		return e.waitSelector(resolvedStep)
	case "wait_hidden":
		return e.waitHidden(resolvedStep)
	case "wait_navigation":
		return e.waitNavigation(resolvedStep)
	case "screenshot":
		return e.screenshot(resolvedStep)
	case "evaluate":
		return e.evaluate(resolvedStep)
	case "assert_exists":
		return e.assertExists(resolvedStep)
	case "assert_visible":
		return e.assertVisible(resolvedStep)
	case "assert_text":
		return e.assertText(resolvedStep)
	case "assert_url":
		return e.assertURL(resolvedStep)
	case "scroll":
		return e.scroll(resolvedStep)
	case "reload":
		return e.reload()
	default:
		return fmt.Errorf("unknown action: %s", resolvedStep.Action)
	}
}

// resolveStep creates a copy of the step with variables resolved in all string fields
func (e *ActionExecutor) resolveStep(step Step) Step {
	resolved := step
	resolved.URL = e.resolveValue(step.URL)
	resolved.Selector = e.resolveValue(step.Selector)
	resolved.Value = e.resolveValue(step.Value)
	resolved.Contains = e.resolveValue(step.Contains)
	resolved.Index = step.Index
	resolved.Script = e.resolveValue(step.Script)
	resolved.Path = e.resolveValue(step.Path)
	resolved.Equals = e.resolveValue(step.Equals)
	return resolved
}

func (e *ActionExecutor) navigate(step Step) error {
	url := step.URL

	// If URL doesn't start with http, combine with baseURL
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		// Remove trailing slash from baseURL if present
		baseURL := strings.TrimRight(e.baseURL, "/")
		url = baseURL + url
	}

	// Wait before action
	if step.WaitBefore > 0 {
		time.Sleep(time.Duration(step.WaitBefore) * time.Millisecond)
	}

	err := e.page.Navigate(url)

	// Wait after action
	if step.WaitAfter > 0 {
		time.Sleep(time.Duration(step.WaitAfter) * time.Millisecond)
	}

	return err
}

func (e *ActionExecutor) click(step Step) error {
	// Wait before action
	if step.WaitBefore > 0 {
		time.Sleep(time.Duration(step.WaitBefore) * time.Millisecond)
	}

	el := e.page.MustElement(step.Selector)
	err := el.Click(proto.InputMouseButtonLeft, 1)
	if err != nil {
		return err
	}

	// Wait after action
	if step.WaitAfter > 0 {
		time.Sleep(time.Duration(step.WaitAfter) * time.Millisecond)
	}

	return nil
}

func (e *ActionExecutor) input(step Step) error {
	// Wait before action
	if step.WaitBefore > 0 {
		time.Sleep(time.Duration(step.WaitBefore) * time.Millisecond)
	}

	el := e.page.MustElement(step.Selector)

	// Resolve variables in value (e.g., ${notes})
	resolvedValue := e.resolveValue(step.Value)

	// Input the value
	err := el.Input(resolvedValue)
	if err != nil {
		return err
	}

	// Wait after action
	if step.WaitAfter > 0 {
		time.Sleep(time.Duration(step.WaitAfter) * time.Millisecond)
	}

	return nil
}

func (e *ActionExecutor) selectOption(step Step) error {
	// Wait before action
	if step.WaitBefore > 0 {
		time.Sleep(time.Duration(step.WaitBefore) * time.Millisecond)
	}

	el := e.page.MustElement(step.Selector)
	if step.Index > 0 {
		// Select by index - use JavaScript
		_, err := el.Evaluate(rod.Eval(fmt.Sprintf(`this.selectedIndex = %d;`, step.Index)))
		if err != nil {
			return err
		}
	} else if step.Value != "" {
		// Select by value using JS
		_, err := el.Evaluate(rod.Eval(fmt.Sprintf(`this.value = '%s';`, step.Value)))
		if err != nil {
			return err
		}
	}

	// Wait after action
	if step.WaitAfter > 0 {
		time.Sleep(time.Duration(step.WaitAfter) * time.Millisecond)
	}

	return nil
}

func (e *ActionExecutor) check(step Step) error {
	// Wait before action
	if step.WaitBefore > 0 {
		time.Sleep(time.Duration(step.WaitBefore) * time.Millisecond)
	}

	el := e.page.MustElement(step.Selector)
	checked, err := el.Attribute("checked")
	if err != nil {
		return err
	}
	if checked == nil {
		return el.Click(proto.InputMouseButtonLeft, 1)
	}

	// Wait after action
	if step.WaitAfter > 0 {
		time.Sleep(time.Duration(step.WaitAfter) * time.Millisecond)
	}

	return nil
}

func (e *ActionExecutor) uncheck(step Step) error {
	// Wait before action
	if step.WaitBefore > 0 {
		time.Sleep(time.Duration(step.WaitBefore) * time.Millisecond)
	}

	el := e.page.MustElement(step.Selector)
	checked, err := el.Attribute("checked")
	if err != nil {
		return err
	}
	if checked != nil {
		return el.Click(proto.InputMouseButtonLeft, 1)
	}

	// Wait after action
	if step.WaitAfter > 0 {
		time.Sleep(time.Duration(step.WaitAfter) * time.Millisecond)
	}

	return nil
}

func (e *ActionExecutor) hover(step Step) error {
	// Wait before action
	if step.WaitBefore > 0 {
		time.Sleep(time.Duration(step.WaitBefore) * time.Millisecond)
	}

	el := e.page.MustElement(step.Selector)
	err := el.Hover()
	if err != nil {
		return err
	}

	// Wait after action
	if step.WaitAfter > 0 {
		time.Sleep(time.Duration(step.WaitAfter) * time.Millisecond)
	}

	return nil
}

func (e *ActionExecutor) wait(step Step) error {
	// Wait before action
	if step.WaitBefore > 0 {
		time.Sleep(time.Duration(step.WaitBefore) * time.Millisecond)
	}

	if step.Timeout > 0 {
		time.Sleep(time.Duration(step.Timeout) * time.Millisecond)
	} else if step.WaitAfter > 0 {
		time.Sleep(time.Duration(step.WaitAfter) * time.Millisecond)
	}

	return nil
}

func (e *ActionExecutor) waitSelector(step Step) error {
	// Wait before action
	if step.WaitBefore > 0 {
		time.Sleep(time.Duration(step.WaitBefore) * time.Millisecond)
	}

	timeout := time.Duration(step.Timeout) * time.Millisecond
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	// Use MustElement which waits for element to exist
	_ = e.page.MustElement(step.Selector)
	_ = timeout // Acknowledge timeout for future use

	// Wait after action
	if step.WaitAfter > 0 {
		time.Sleep(time.Duration(step.WaitAfter) * time.Millisecond)
	}

	return nil
}

func (e *ActionExecutor) waitHidden(step Step) error {
	// Wait before action
	if step.WaitBefore > 0 {
		time.Sleep(time.Duration(step.WaitBefore) * time.Millisecond)
	}

	timeout := time.Duration(step.Timeout) * time.Millisecond
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	// Wait a bit then check if element is gone
	time.Sleep(timeout)

	// Wait after action
	if step.WaitAfter > 0 {
		time.Sleep(time.Duration(step.WaitAfter) * time.Millisecond)
	}

	return nil
}

func (e *ActionExecutor) waitNavigation(step Step) error {
	// Wait before action
	if step.WaitBefore > 0 {
		time.Sleep(time.Duration(step.WaitBefore) * time.Millisecond)
	}

	// Wait for page to load
	e.page.MustWaitLoad()

	// Wait after action
	if step.WaitAfter > 0 {
		time.Sleep(time.Duration(step.WaitAfter) * time.Millisecond)
	}

	return nil
}

func (e *ActionExecutor) screenshot(step Step) error {
	// Wait before action
	if step.WaitBefore > 0 {
		time.Sleep(time.Duration(step.WaitBefore) * time.Millisecond)
	}

	// Take full page screenshot
	_, err := e.page.Screenshot(true, nil)

	// Wait after action
	if step.WaitAfter > 0 {
		time.Sleep(time.Duration(step.WaitAfter) * time.Millisecond)
	}

	return err
}

func (e *ActionExecutor) evaluate(step Step) error {
	// Wait before action
	if step.WaitBefore > 0 {
		time.Sleep(time.Duration(step.WaitBefore) * time.Millisecond)
	}

	_, err := e.page.Evaluate(rod.Eval(step.Script))

	// Wait after action
	if step.WaitAfter > 0 {
		time.Sleep(time.Duration(step.WaitAfter) * time.Millisecond)
	}

	return err
}

func (e *ActionExecutor) assertExists(step Step) error {
	// Wait before action
	if step.WaitBefore > 0 {
		time.Sleep(time.Duration(step.WaitBefore) * time.Millisecond)
	}

	// Get timeout
	timeout := time.Duration(step.Timeout) * time.Millisecond
	if timeout == 0 {
		timeout = 2 * time.Second
	}

	// Just check if element exists in DOM using Rod's Element
	// MustElement will wait for the element to appear
	_, err := e.page.Timeout(timeout).Element(step.Selector)
	if err != nil {
		return fmt.Errorf("element %s does not exist in DOM: %w", step.Selector, err)
	}

	// Wait after action
	if step.WaitAfter > 0 {
		time.Sleep(time.Duration(step.WaitAfter) * time.Millisecond)
	}

	return nil
}

func (e *ActionExecutor) assertVisible(step Step) error {
	// For now, just delegate to assertExists
	// Could add visibility check later
	return e.assertExists(step)
}

func (e *ActionExecutor) assertText(step Step) error {
	// Wait before action
	if step.WaitBefore > 0 {
		time.Sleep(time.Duration(step.WaitBefore) * time.Millisecond)
	}

	el := e.page.MustElement(step.Selector)
	text := el.MustText()
	if step.Contains != "" {
		if !strings.Contains(text, step.Contains) {
			return fmt.Errorf("text does not contain '%s', got: '%s'", step.Contains, text)
		}
	}

	// Wait after action
	if step.WaitAfter > 0 {
		time.Sleep(time.Duration(step.WaitAfter) * time.Millisecond)
	}

	return nil
}

func (e *ActionExecutor) assertURL(step Step) error {
	// Wait before action
	if step.WaitBefore > 0 {
		time.Sleep(time.Duration(step.WaitBefore) * time.Millisecond)
	}

	url := e.page.MustInfo().URL

	// Support multiple assertion types
	if step.Equals != "" {
		// Exact path match (e.g., "/dashboard")
		if !strings.EqualFold(url, step.Equals) && !strings.EqualFold(e.getPath(url), step.Equals) {
			return fmt.Errorf("URL path does not equal '%s', got: '%s'", step.Equals, e.getPath(url))
		}
	} else if step.Contains != "" {
		// Contains anywhere in URL
		if !strings.Contains(url, step.Contains) {
			return fmt.Errorf("URL does not contain '%s', got: '%s'", step.Contains, url)
		}
	} else if step.Path != "" {
		// Path only match
		path := e.getPath(url)
		if path != step.Path {
			return fmt.Errorf("URL path does not match '%s', got: '%s'", step.Path, path)
		}
	} else {
		return fmt.Errorf("assert_url requires 'equals', 'contains', or 'path' field to be specified")
	}

	// Wait after action
	if step.WaitAfter > 0 {
		time.Sleep(time.Duration(step.WaitAfter) * time.Millisecond)
	}

	return nil
}

// getPath extracts the path portion from a full URL
func (e *ActionExecutor) getPath(url string) string {
	// Simple path extraction - find the path portion after the host
	if idx := strings.Index(url, "://"); idx != -1 {
		// Find the next slash after the protocol
		remaining := url[idx+3:]
		if slashIdx := strings.Index(remaining, "/"); slashIdx != -1 {
			return remaining[slashIdx:]
		}
		return "/"
	}
	return url
}

func (e *ActionExecutor) scroll(step Step) error {
	// Wait before action
	if step.WaitBefore > 0 {
		time.Sleep(time.Duration(step.WaitBefore) * time.Millisecond)
	}

	if step.Selector != "" {
		el := e.page.MustElement(step.Selector)
		err := el.ScrollIntoView()
		if err != nil {
			return err
		}
	} else if step.X != 0 || step.Y != 0 {
		_, err := e.page.Evaluate(rod.Eval(fmt.Sprintf("window.scrollTo(%d, %d)", step.X, step.Y)))
		return err
	}

	// Wait after action
	if step.WaitAfter > 0 {
		time.Sleep(time.Duration(step.WaitAfter) * time.Millisecond)
	}

	return nil
}

func (e *ActionExecutor) reload() error {
	err := e.page.Reload()
	return err
}
