# Rod YAML Test Framework

A comprehensive browser automation test suite using Go's Rod library with YAML-based test definitions.

## Quick Start

### Build the Application

```bash
# Build the test runner
go build -o testrunner .
```

### Run Tests

```bash
# Run all stages from a config file (uses timestamp as name)
./testrunner -f tests/smoke.yaml

# Run with a custom name
./testrunner -f tests/smoke.yaml -n "my-test-run"

# Run specific stages
./testrunner -f tests/smoke.yaml -s login,add_entity

# Run all stages explicitly
./testrunner -f tests/smoke.yaml -s all

# Run with visible browser (for debugging)
./testrunner -f tests/smoke.yaml -headless=false

# List available stages in a config
./testrunner -f tests/smoke.yaml -list
```

## Command-Line Options

| Flag | Description | Default |
|------|-------------|---------|
| `-f` | Test config file path | `tests/default.yaml` |
| `-n` | Run name (used for log file) | Timestamp |
| `-s` | Stages to run (comma-separated, or 'all') | Config file settings |
| `-headless` | Run browser in headless mode | `true` |
| `-list` | List available stages in config | `false` |

## Configuration File Format

Create YAML files in the `tests/` directory:

```yaml
version: "1.0"

settings:
  base_url: "http://localhost:3000"
  headless: true
  timeout: 30000
  screenshot_on_fail: true
  viewport:
    width: 1920
    height: 1080

stages:
  login:
    description: "User login flow"
    steps:
      - action: navigate
        url: "/login"
      - action: input
        selector: "[abc-ref='field-username']"
        value: "admin"
      - action: input
        selector: "[abc-ref='field-password']"
        value: "secret123"
      - action: click
        selector: "[abc-ref='btn-submit-login']"
        wait: 1000
      - action: assert_url
        contains: "/dashboard"

  add_entity:
    steps:
      - action: navigate
        url: "/entities"
      - action: click
        selector: "[abc-ref='btn-add-do-something']"
        wait: 500
      - action: input
        selector: "[abc-ref='field-item-name']"
        value: "chicken"
      - action: click
        selector: "[abc-ref='btn-save-entity']"
        wait: 1000

execution:
  run_stages:
    - login
    - add_entity
```

## Supported Actions

| Action | Description | Parameters |
|--------|-------------|------------|
| `navigate` | Go to URL | `url` |
| `click` | Click element | `selector`, `wait` |
| `input` / `type` | Input text | `selector`, `value`, `clear_first` |
| `select` | Dropdown selection | `selector`, `value` or `index` |
| `check` | Check checkbox | `selector` |
| `uncheck` | Uncheck checkbox | `selector` |
| `hover` | Hover over element | `selector` |
| `wait` | Wait/delay | `duration` (ms) |
| `wait_selector` | Wait for element | `selector`, `timeout` |
| `wait_hidden` | Wait for element to disappear | `selector`, `timeout` |
| `wait_navigation` | Wait for navigation | - |
| `screenshot` | Take screenshot | - |
| `evaluate` | Run JavaScript | `script` |
| `assert_visible` | Assert element exists | `selector` |
| `assert_text` | Assert element text | `selector`, `contains` |
| `assert_url` | Assert current URL | `contains` |
| `scroll` | Scroll page | `selector` or `x`, `y` |
| `reload` | Reload page | - |

## Selector Types

Rod supports multiple selector formats:

- **CSS**: `.class`, `#id`, `div[p]`
- **Attribute**: `[abc-ref='btn-add']`, `[abc-ref^='entity-']` (starts-with)
- **XPath**: `//button[@abc-ref='btn-add']`
- **Text**: `text=Submit`, `text*=Add`

## Stage Features

### Skip Stages

Set `ignore: true` to skip a stage:

```yaml
stages:
  do_something_strange:
    ignore: true  # This stage will be skipped
    steps:
      - action: navigate
        url: "/debug"
```

### Stage Dependencies

Stages run sequentially in a single browser session, so login state persists across stages.

## Variables

Variables allow you to generate dynamic data and reuse it across stages. Define them at the root level of your YAML file.

### Variable Types

- **`auto`** - Generates a random alphanumeric string (default 8 characters)
- **`static`** - Uses a fixed value you provide

### Defining Variables

```yaml
version: "1.0"
settings:
  base_url: "http://localhost:3000"

# Global variables - available to ALL stages
stage_variables:
  notes:
    type: auto
    length: 10
  reference:
    type: static
    value: "My-Fixed-Value"
  ticket_id:
    type: auto
    length: 6

stages:
  login:
    steps:
      - action: navigate
        url: "/login"
      - action: input
        selector: "[off-ref='field-username']"
        value: "admin"
      - action: input
        selector: "[off-ref='field-password']"
        value: "secret"
      - action: click
        selector: "[off-ref='btn-submit']"

  add_timesheet:
    steps:
      - action: navigate
        url: "/timesheet/new"
      - action: input
        selector: "[off-ref='input-notes']"
        value: "${notes}"  # Replaces with generated value like "aB3xK9mNp"
      - action: input
        selector: "[off-ref='input-ref']"
        value: "${reference}"  # Replaces with "My-Fixed-Value"
      - action: assert_exists
        selector: "[off-ref='row-${ticket_id}']"  # Can use in selectors too!
```

### Variable Usage in Steps

Use `${variable_name}` syntax in any step field:

| Field | Example | Description |
|-------|---------|-------------|
| `value` | `"${notes}"` | Input dynamic values |
| `selector` | `"[data-id='${id}']"` | Build dynamic selectors |
| `url` | `"/entity/${entity_id}"` | Dynamic navigation |

### How Variables Work

1. Variables are initialized **once** at the start of the test run
2. All stages share the same variable values
3. Logs show initialized variables:
   ```
   📝 Initializing global variables:
     ${notes} = aB3xK9mNp
     ${reference} = My-Fixed-Value
     ${ticket_id} = xy7Zq2
   ```

## Output Files

Log files are saved to the `completed/` directory:

```
completed/
├── my-test-run_2026-03-19_10-32-15.log
└── 2026-03-19_11-00-00.log
```

Each log contains:
- Timestamp for each step
- Stage pass/fail status
- Duration for each stage
- Full run summary

## Project Structure

```
project/
├── go.mod              # Dependencies
├── main.go             # Entry point
├── testrunner          # Compiled binary
├── runner/
│   ├── config.go       # YAML parsing
│   ├── actions.go      # Rod action handlers
│   └── executor.go     # Stage execution & logging
├── tests/
│   ├── smoke.yaml      # Example test config
│   └── ...
└── completed/          # Log output directory
```

## Dependencies

The project uses:

- `github.com/go-rod/rod` - Browser automation
- `gopkg.in/yaml.v3` - YAML parsing
- `github.com/sirupsen/logrus` - Logging
- `github.com/joho/godotenv` - Environment variables
