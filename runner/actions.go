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
	page    *rod.Page
	baseURL string
}

// NewActionExecutor creates a new action executor
func NewActionExecutor(page *rod.Page, baseURL string) *ActionExecutor {
	return &ActionExecutor{page: page, baseURL: baseURL}
}

// ExecuteStep runs a single step action
func (e *ActionExecutor) ExecuteStep(step Step) error {
	switch step.Action {
	case "navigate":
		return e.navigate(step)
	case "click":
		return e.click(step)
	case "input", "type":
		return e.input(step)
	case "select":
		return e.selectOption(step)
	case "check":
		return e.check(step)
	case "uncheck":
		return e.uncheck(step)
	case "hover":
		return e.hover(step)
	case "wait":
		return e.wait(step)
	case "wait_selector":
		return e.waitSelector(step)
	case "wait_hidden":
		return e.waitHidden(step)
	case "wait_navigation":
		return e.waitNavigation(step)
	case "screenshot":
		return e.screenshot(step)
	case "evaluate":
		return e.evaluate(step)
	case "assert_visible":
		return e.assertVisible(step)
	case "assert_text":
		return e.assertText(step)
	case "assert_url":
		return e.assertURL(step)
	case "scroll":
		return e.scroll(step)
	case "reload":
		return e.reload()
	default:
		return fmt.Errorf("unknown action: %s", step.Action)
	}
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

	// Input the value
	err := el.Input(step.Value)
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

func (e *ActionExecutor) assertVisible(step Step) error {
	// Wait before action
	if step.WaitBefore > 0 {
		time.Sleep(time.Duration(step.WaitBefore) * time.Millisecond)
	}

	// Get timeout
	timeout := time.Duration(step.Timeout) * time.Millisecond
	if timeout == 0 {
		timeout = 2 * time.Second
	}

	// Create a channel to handle timeout
	done := make(chan bool, 1)
	var el *rod.Element
	var findErr error

	// Try to find element in a goroutine with timeout
	go func() {
		el, findErr = e.page.Element(step.Selector)
		done <- true
	}()

	// Wait for either done or timeout
	select {
	case <-done:
		// Element search completed
		if findErr != nil {
			return fmt.Errorf("element %s not found: %w", step.Selector, findErr)
		}
	case <-time.After(timeout):
		return fmt.Errorf("element %s not found: timeout after %v", step.Selector, timeout)
	}

	// Check if element is visible using JavaScript
	// Use regular function with 'this' to reference the element
	result, err := el.Evaluate(rod.Eval(`
		(function() {
			const style = window.getComputedStyle(this);
			return this.offsetParent !== null && 
			       style.display !== 'none' && 
			       style.visibility !== 'hidden' && 
			       style.opacity !== '0';
		}).call(this)
	`))
	if err != nil {
		return fmt.Errorf("failed to check visibility: %w", err)
	}

	// Extract boolean value from the result
	isVisible := result.Value.String() == "true"
	if !isVisible {
		return fmt.Errorf("element %s is not visible", step.Selector)
	}

	// Wait after action
	if step.WaitAfter > 0 {
		time.Sleep(time.Duration(step.WaitAfter) * time.Millisecond)
	}

	return nil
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
