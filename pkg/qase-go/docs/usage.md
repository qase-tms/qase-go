# Usage Guide

This guide provides comprehensive documentation for using the Qase Go SDK in your testing projects.

## Table of Contents

- [Installation](#installation)
- [Configuration](#configuration)
- [Basic Usage](#basic-usage)
- [Test Metadata](#test-metadata)
- [Step Metadata](#step-metadata)
- [Assertions](#assertions)
- [Test Run Management](#test-run-management)
- [Advanced Features](#advanced-features)
- [Best Practices](#best-practices)

## Installation

### Go Modules

```bash
go get github.com/qase-tms/qase-go/pkg/qase-go
```

### Import

```go
import "github.com/qase-tms/qase-go/pkg/qase-go/qase"
```

## Configuration

The SDK supports multiple configuration methods with flexible fallback options.

### Configuration File

Create a `qase.config.json` file in your project root:

```json
{
  "mode": "testops",
  "fallback": "report",
  "debug": false,
  "logging": {
    "console": true,
    "file": true
  },
  "testops": {
    "api": {
      "token": "your-api-token",
      "host": "qase.io"
    },
    "project": "your-project-code",
    "run": {
      "title": "Nightly regression",
      "description": "Started from CI"
    },
    "batch": {
      "size": 100
    },
    "statusFilter": ["skipped"]
  },
  "report": {
    "connection": {
      "local": {
        "path": "./build/qase-report",
        "format": "json"
      }
    }
  }
}
```

If your workspace is on the EU cluster (you open Qase at `app-eu.qase.io`), set `host` to `eu.qase.io` (Go reporter 1.2.2 or later). The default, `qase.io`, is the US cluster.

**Configuration Options:**

- `mode`: "testops", "report", or "off"
- `fallback`: Fallback mode if main mode fails
- `debug`: Enable debug logging
- `logging.console`: Enable console logging (default: true)
- `logging.file`: Enable file logging (default: true). Setting both `console` and `file` to `false` keeps both enabled
- `testops.api.host`: API host (default: "qase.io"). Use "eu.qase.io" for the EU cluster or your enterprise host, e.g. "example.qase.io" — requests then go to `https://api-<host>/v1` and `/v2`
- `testops.run.id`: ID of an existing test run. Without it, the reporter creates a run
- `testops.run.title`: Title of a run the reporter creates (default: "Automated run <date and time>")
- `testops.run.description`: Description of a run the reporter creates
- `testops.run.complete`: Complete the run after the results are sent (default: `true` for a created run, `false` for a run given by ID)
- `testops.batch.size`: Batch size for result uploads (default: 100, maximum: 200 — larger values are clamped to 200, because the API rejects bigger requests)
- `testops.statusFilter`: Array of test result statuses to exclude from TestOps reporting
- `report.connection.local.path`: Directory for the local report (default: "./build/qase-report")
- `report.connection.local.format`: "json", the only format written

`environment`, `captureLogs`, `testops.defect` and `report.driver` are accepted for compatibility with the other Qase reporters, but the Go reporter does not use them yet.

See [Test Run Management](#test-run-management) for how runs are created and completed.

### Environment Variables

```bash
# Main Configuration
export QASE_MODE=testops
export QASE_FALLBACK=report
export QASE_DEBUG=false

# Logging Configuration
export QASE_LOGGING_CONSOLE=true
export QASE_LOGGING_FILE=true

# TestOps Configuration
export QASE_TESTOPS_API_TOKEN=your-api-token
export QASE_TESTOPS_PROJECT=your-project-code
export QASE_TESTOPS_RUN_TITLE="Nightly regression"
export QASE_TESTOPS_API_HOST=qase.io  # eu.qase.io for the EU cluster
export QASE_TESTOPS_BATCH_SIZE=100
export QASE_TESTOPS_STATUS_FILTER=skipped

# Report Configuration
export QASE_REPORT_CONNECTION_PATH=./build/qase-report
export QASE_REPORT_CONNECTION_FORMAT=json
```

### Programmatic Configuration

The reporter is created from `qase.config.json` and environment variables when the `qase` package is loaded. `InitializeGlobalWithConfig` replaces it with one built from your config. It doesn't validate the config, so call `Validate` first:

```go
import "github.com/qase-tms/qase-go/pkg/qase-go/config"

cfg := &config.Config{
    Mode:     "testops",
    Fallback: "report",
    Debug:    true,
    Logging: config.LoggingConfig{
        Console: true,
        File:    true,
    },
    TestOps: config.TestOpsConfig{
        API: config.APIConfig{
            Token: "your-api-token",
            Host:  "qase.io", // "eu.qase.io" for the EU cluster
        },
        Project: "your-project-code",
        Run: config.RunConfig{
            Title: "Nightly regression", // Or ID: &runID to report to an existing run
        },
    },
    Report: config.ReportConfig{
        Connection: config.ConnectionConfig{
            Local: config.LocalConfig{
                Path:   "./reports",
                Format: "json",
            },
        },
    },
}

if err := cfg.Validate(); err != nil {
    log.Fatal(err)
}
if err := qase.InitializeGlobalWithConfig(cfg); err != nil {
    log.Fatal(err)
}
```

## Basic Usage

### Package Setup

Add `TestMain` to each package. Results are collected while the tests run and sent from `TestMain` after they finish; without it, nothing is sent and the reporter logs a warning:

```go
// TestMain ensures that results are sent for this package
func TestMain(m *testing.M) {
    qase.TestMainForPackage(m)
}
```

### Simple Test

```go
func TestLoginFlow(t *testing.T) {
    qase.Test(t, qase.TestMetadata{
        Title:       "User Login Flow",
        Description: "Test the complete user login process",
    }, func() {
        // Test logic here
        qase.True(t, true, "Login should succeed")
    })
}
```

### Test with Steps

```go
func TestCheckoutProcess(t *testing.T) {
    qase.Test(t, qase.TestMetadata{
        Title:       "Checkout Process",
        Description: "Test the complete checkout flow",
    }, func() {
        qase.Step(t, qase.StepMetadata{
            Name:           "Add item to cart",
            ExpectedResult: "Item should be added to cart successfully",
        }, func() {
            qase.AddMessage("Adding product to shopping cart")
            qase.True(t, addItemToCart(), "Item should be added to cart")
        })
        
        qase.Step(t, qase.StepMetadata{
            Name:           "Proceed to checkout",
            ExpectedResult: "User should be redirected to checkout page",
        }, func() {
            qase.AddMessage("Navigating to checkout")
            qase.True(t, proceedToCheckout(), "Should proceed to checkout")
        })
        
        qase.Step(t, qase.StepMetadata{
            Name:           "Complete payment",
            ExpectedResult: "Payment should be processed successfully",
        }, func() {
            qase.AddMessage("Processing payment")
            qase.True(t, completePayment(), "Payment should be completed")
        })
    })
}
```

## Test Metadata

The `TestMetadata` struct provides comprehensive test information:

```go
type TestMetadata struct {
    // Test case IDs in Qase to link the result to
    QaseIDs []int64

    // Core test information
    Title       string // Test title
    Description string // Test description
    Comment     string // Test comment
    
    // Suite information
    Suite []string // Test suite hierarchy
    
    // Metadata fields
    Fields map[string]string // Custom fields

    // Parameters
    Parameters map[string]string // Test parameters

    // Group parameters
    GroupParameters map[string]string // Group parameters

    // Tags
    Tags []string // Tags to assign to the test case

    // Test control
    Ignore bool // Skip the Go test: the body does not run and nothing is reported, even in off mode
}
```

### Linking to Test Cases

`QaseIDs` links the result to existing test cases. Without it, the result is linked by its suite path and title. If `Suite` is empty, the suite path is built from the test file's directory relative to `go.mod` and the file name without `_test.go`.

```go
qase.Test(t, qase.TestMetadata{
    Title:   "Login with valid credentials",
    QaseIDs: []int64{42},
}, func() {
    // Test logic
})
```

### Test Outcomes

| What happens in the test | Status in Qase | `go test` |
|---|---|---|
| The test body returns normally | `passed` | PASS |
| `t.Error`, `t.Fatal` or a failed assertion | `failed` | FAIL |
| `t.Skip` | `skipped` | SKIP |
| The test body panics | `invalid`, with the panic and its stacktrace | FAIL; the remaining tests still run |

For a failed test, Qase receives the status and a stacktrace, but not the text of the failed assertion yet.

A step gets its own status: `failed` when it fails or panics, `skipped` when it calls `t.Skip`, otherwise `passed`. A non-fatal `t.Error` inside a step that runs after an earlier failure can't be told apart from that failure, so such a step is reported as `passed`.

### Parallel Tests and Subtests

Tests wrapped in `qase.Test` can call `t.Parallel()` and can be nested with `t.Run`: each `qase.Test` reports its own result with its own steps. A `qase.Step` inside a `t.Run` subtest without its own `qase.Test` is added to the enclosing test.

`qase.AddMessage`, `qase.AddAttachments` and `qase.AttachContent` don't take `t`, so in parallel tests they can't tell which test is calling them and are ignored with a warning. Use `qase.AddMessageT`, `qase.AddAttachmentsT` and `qase.AttachContentT` there:

```go
func TestCheckout(t *testing.T) {
    for _, region := range []string{"eu", "us"} {
        region := region
        t.Run(region, func(t *testing.T) {
            t.Parallel()
            qase.Test(t, qase.TestMetadata{Title: "Checkout in " + region}, func() {
                qase.Step(t, qase.StepMetadata{Name: "Pay"}, func() {
                    qase.AddMessageT(t, "paid in "+region)
                })
            })
        })
    }
}
```

## Step Metadata

The `StepMetadata` struct provides information for test steps:

```go
type StepMetadata struct {
    Name           string // Step name
    ExpectedResult string // Expected result description
    Data           string // Step data/input
}
```

### Step Examples

```go
// Basic step
qase.Step(t, qase.StepMetadata{
    Name:           "Login with valid credentials",
    ExpectedResult: "User should be logged in successfully",
}, func() {
    qase.AddMessage("Entering username and password")
    qase.True(t, login("user", "pass"), "Login should succeed")
})

// Step with data
qase.Step(t, qase.StepMetadata{
    Name:           "Process payment",
    ExpectedResult: "Payment should be processed successfully",
    Data:           "amount: 100, currency: USD",
}, func() {
    qase.AddMessage("Processing payment of $100")
    qase.True(t, processPayment(100, "USD"), "Payment should complete")
})
```

### Tags

Use the `Tags` field to assign tags to test cases. Tags are sent as a comma-separated string to the Qase API.

```go
// Basic tags usage
qase.Test(t, qase.TestMetadata{
    Title: "Login Test",
    Tags:  []string{"smoke", "regression"},
}, func() {
    // Test logic
})

// Tags with other metadata
qase.Test(t, qase.TestMetadata{
    Title:   "Payment Flow",
    QaseIDs: []int64{101},
    Suite:   []string{"E-commerce", "Payment"},
    Tags:    []string{"smoke", "critical"},
    Fields: map[string]string{
        "severity": "critical",
    },
}, func() {
    // Test logic
})

// Alternative: tags via Fields map
qase.Test(t, qase.TestMetadata{
    Title: "Checkout Test",
    Fields: map[string]string{
        "tags": "smoke,regression",
    },
}, func() {
    // Test logic
})
```

Duplicate values in `Tags` are removed when results are sent. If both `Tags` and `Fields["tags"]` are set, `Tags` is used.

### Examples

```go
// Basic metadata
qase.Test(t, qase.TestMetadata{
    Title: "API Authentication Test",
}, func() {
    // Test logic
})

// Rich metadata
qase.Test(t, qase.TestMetadata{
    Title:       "User Registration Flow",
    Description: "Test user registration with email verification",
    Comment:     "Registration Flow Test",
    Suite:       []string{"Authentication", "Registration"},
    Tags:        []string{"smoke"},
    Fields: map[string]string{
        "environment": "staging",
        "browser":     "chrome",
        "version":     "1.0.0",
    },
    Parameters: map[string]string{
        "test_type": "integration",
    },
    GroupParameters: map[string]string{
        "login":    "admin",
        "password": "secret",
    },
}, func() {
    // Test logic
})

// Group parameters are sent together with Parameters; their names are also
// sent as one group, so Qase treats login and password as one combination.

// Nested suites
qase.Test(t, qase.TestMetadata{
    Title: "Payment Processing",
    Suite: []string{"E-commerce", "Payment", "Credit Card"},
}, func() {
    // Test logic
})
```

## Assertions

The `qase` package re-exports the most used assertions from [testify/assert](https://pkg.go.dev/github.com/stretchr/testify/assert). They behave exactly like testify: a failed assertion marks the test as failed.

### Basic Assertions

```go
// Boolean assertions
qase.True(t, condition, "message")
qase.False(t, condition, "message")

// Equality assertions
qase.Equal(t, expected, actual, "message")
qase.NotEqual(t, expected, actual, "message")
qase.EqualValues(t, expected, actual, "message")
qase.NotEqualValues(t, expected, actual, "message")
```

### Error Assertions

```go
// Error handling
qase.Error(t, err, "message")
qase.NoError(t, err, "message")
qase.EqualError(t, err, expectedMessage, "message")
qase.ErrorIs(t, err, target, "message")
qase.ErrorAs(t, err, target, "message")
```

### String Assertions

```go
// String operations
qase.Contains(t, str, substr, "message")
qase.NotContains(t, str, substr, "message")
qase.Regexp(t, rx, str, "message")
qase.NotRegexp(t, rx, str, "message")
```

### Numeric Assertions

```go
// Numeric comparisons
qase.Greater(t, e1, e2, "message")
qase.GreaterOrEqual(t, e1, e2, "message")
qase.Less(t, e1, e2, "message")
qase.LessOrEqual(t, e1, e2, "message")
qase.Zero(t, value, "message")
qase.NotZero(t, value, "message")
```

### Collection Assertions

```go
// Collection operations
qase.Empty(t, object, "message")
qase.NotEmpty(t, object, "message")
qase.Len(t, object, length, "message")
qase.Same(t, expected, actual, "message")
qase.NotSame(t, expected, actual, "message")
qase.Subset(t, list, subset, "message")
qase.NotSubset(t, list, subset, "message")
qase.ElementsMatch(t, listA, listB, "message")
```

## Advanced Features

### Add Messages

Use `qase.AddMessage` to add informational messages to the test result. Messages added inside a step also go to the test result, not to the step. In parallel tests use `qase.AddMessageT(t, message)`, see [Parallel Tests and Subtests](#parallel-tests-and-subtests):

```go
qase.Step(t, qase.StepMetadata{
    Name:           "User Registration",
    ExpectedResult: "User should be registered successfully",
}, func() {
    qase.AddMessage("Filling registration form")
    qase.AddMessage("Submitting form data")
    qase.True(t, registerUser("john@example.com", "password123"), "Registration should succeed")
})
```

### Status Filtering

The SDK supports filtering test results by status when reporting to TestOps. This allows you to exclude certain test result statuses from being sent to Qase TestOps, which can be useful for reducing noise in your test reports or focusing on specific types of results.

#### Status Filter Configuration

Add the `statusFilter` field to your TestOps configuration:

```json
{
  "mode": "testops",
  "testops": {
    "api": {
      "token": "your-api-token",
      "host": "qase.io"
    },
    "project": "your-project-code",
    "run": {
      "id": 123
    },
    "statusFilter": ["passed", "failed"]
  }
}
```

#### Environment Variable

You can also configure status filtering using environment variables:

```bash
export QASE_TESTOPS_STATUS_FILTER=passed,failed
```

#### Supported Statuses

The following test result statuses can be filtered:

- `passed` - Test passed successfully
- `failed` - Test failed
- `blocked` - Test was blocked
- `skipped` - Test was skipped
- `in_progress` - Test is in progress
- `invalid` - Test result is invalid

#### How It Works

- **Exclusion Logic**: Statuses listed in `statusFilter` are **excluded** from TestOps reporting
- **Case Insensitive**: Status comparison is case-insensitive
- **Empty Filter**: If `statusFilter` is empty or not specified, all results are sent to TestOps
- **Debug Logging**: When debug mode is enabled, filtered results are logged

#### Configuration Examples

**Exclude only passed tests:**

```json
{
  "testops": {
    "statusFilter": ["passed"]
  }
}
```

This will send `failed`, `blocked`, `skipped`, `in_progress`, and `invalid` results to TestOps, but exclude `passed` results.

**Exclude multiple statuses:**

```json
{
  "testops": {
    "statusFilter": ["passed", "skipped"]
  }
}
```

This will send only `failed`, `blocked`, `in_progress`, and `invalid` results to TestOps.

**Exclude all statuses:**

```json
{
  "testops": {
    "statusFilter": ["passed", "failed", "blocked", "skipped", "in_progress", "invalid"]
  }
}
```

This will prevent any results from being sent to TestOps.

#### Use Cases

- **Focus on Failures**: Exclude `passed` and `skipped` results to focus only on test failures
- **Reduce Noise**: Exclude `skipped` tests from reports to reduce clutter
- **Debug Mode**: Exclude `passed` tests during debugging to focus on problematic areas

### Multi-package Testing

For multi-package projects, add `TestMain` to each package to ensure proper initialization and result reporting:

```go
// TestMain ensures that results are sent for this package
func TestMain(m *testing.M) {
    qase.TestMainForPackage(m)
}
```

**Important**: Add this function **once per package**. It sends the package's results to Qase TestOps or saves them to local files after the tests finish.

### Test Run Management

Without a run ID, the reporter creates a test run when it sends the first results, and completes it after the last package has sent its results (Go reporter 1.3.0 or later). The run is created with the title from `testops.run.title`, or `Automated run <date and time>`.

`go test ./...` starts a separate test binary for each package. All packages of one `go test` invocation report to the same run, and the run is completed when the last package with `qase.TestMainForPackage` finishes. If packages run one after another, the run can be completed before a later package sends its results; Qase still adds those results to the run. Test binaries started outside `go test` (for example, built with `go test -c`) each create their own run.

| Configuration | Run used | Completed |
|---|---|---|
| No `run.id` | Created by the reporter | Yes, unless `run.complete` is `false` |
| `run.id` set | The given run | Only if `run.complete` is `true` |

A run given by ID is left open by default, because other jobs may still report to it.

#### Using an Existing Test Run

Create a run before the tests and pass its ID as `QASE_TESTOPS_RUN_ID`, for example when several CI jobs report to one run.

On the EU cluster, use `https://api-eu.qase.io` in place of `https://api.qase.io` in the cURL examples below, and add `--api-host api-eu.qase.io` to the qasectl commands.

You can create a test run using:

**cURL:**

```bash
curl --request POST \
     --url https://api.qase.io/v1/run/DEMO \
     --header 'Token: YOUR_TOKEN' \
     --header 'accept: application/json' \
     --header 'content-type: application/json' \
     --data '
{
  "title": "My test run"
}
'
```

**qasectl CLI:**

```bash
qasectl testops run create --project DEMO --token <token> --title "My test run"
```

When all jobs have reported, complete the run using:

**cURL:**

```bash
curl --request POST \
     --url https://api.qase.io/v1/run/DEMO/1/complete \
     --header 'Token: YOUR_TOKEN' \
     --header 'accept: application/json'
```

**qasectl CLI:**

```bash
qasectl testops run complete --project DEMO --token <token> --id 1
```

**GitHub Actions:**

If you're using GitHub, we provide ready-to-use actions:

- [Create test runs](https://github.com/qase-tms/gh-actions/run-create)
- [Complete test runs](https://github.com/qase-tms/gh-actions/run-complete)

### Attachments

Add screenshots, logs, and other files to test results. In parallel tests use `qase.AddAttachmentsT(t, paths...)` and `qase.AttachContentT(t, name, content, mimeType)`:

```go
func TestWithAttachments(t *testing.T) {
    qase.Test(t, qase.TestMetadata{
        Title:       "Test with Attachments",
        Description: "Demonstrates adding attachments to test results",
    }, func() {
        qase.AddMessage("Testing with attachments")
        
        // Add file attachment
        qase.AddAttachments("../go.mod")
        
        // Add content attachment
        qase.AttachContent("log.txt", "My logs", "text/plain")
        
        qase.True(t, true)
    })
}
```

## Best Practices

### 1. Always Add TestMain

Add `TestMain` to each package to ensure proper initialization:

```go
// TestMain ensures that results are sent for this package
func TestMain(m *testing.M) {
    qase.TestMainForPackage(m)
}
```

### 2. Use Descriptive Test Names

```go
// Good
func TestUserLoginWithValidCredentials(t *testing.T) {
    // Test logic
}

// Avoid
func TestLogin(t *testing.T) {
    // Test logic
}
```

### 3. Add Comprehensive Metadata

```go
qase.Test(t, qase.TestMetadata{
    Title:       "User Registration with Email Verification",
    Description: "Test the complete user registration flow including email verification step",
    Comment:     "Critical registration test",
    Suite:       []string{"Authentication", "Registration"},
    Fields: map[string]string{
        "environment": "staging",
        "browser":     "chrome",
        "version":     "1.0.0",
    },
    Parameters: map[string]string{
        "test_type": "critical",
    },
}, func() {
    // Test logic
})
```

### 4. Use Steps for Complex Tests

```go
qase.Test(t, qase.TestMetadata{
    Title: "E-commerce Checkout Flow",
}, func() {
    qase.Step(t, qase.StepMetadata{
        Name:           "Add item to cart",
        ExpectedResult: "Item should be added to cart successfully",
    }, func() {
        qase.AddMessage("Adding product to shopping cart")
        qase.True(t, addItemToCart(), "Item should be added")
    })
    
    qase.Step(t, qase.StepMetadata{
        Name:           "Proceed to checkout",
        ExpectedResult: "User should be redirected to checkout page",
    }, func() {
        qase.AddMessage("Navigating to checkout")
        qase.True(t, proceedToCheckout(), "Should proceed to checkout")
    })
    
    qase.Step(t, qase.StepMetadata{
        Name:           "Complete payment",
        ExpectedResult: "Payment should be processed successfully",
    }, func() {
        qase.AddMessage("Processing payment")
        qase.True(t, completePayment(), "Payment should complete")
    })
})
```

### 5. Handle Errors Appropriately

```go
func TestWithErrorHandling(t *testing.T) {
    qase.Test(t, qase.TestMetadata{
        Title: "API Error Handling",
    }, func() {
        // Test error scenarios
        err := callAPI()
        qase.Error(t, err, "API should return error for invalid input")
        qase.EqualError(t, err, "invalid input", "Error message should match")
    })
}
```

### 6. Use Attachments for Debugging

```go
func TestWithScreenshots(t *testing.T) {
    qase.Test(t, qase.TestMetadata{
        Title: "UI Test with Screenshots",
    }, func() {
        // Take screenshot on failure
        if !performUIAction() {
            qase.AddMessage("UI action failed, taking screenshot")
            qase.AddAttachments("screenshot.png")
            qase.AttachContent("error.log", "UI action failed at step 3", "text/plain")
        }
    })
}
```

### 7. Configure Fallbacks

```go
cfg := &config.Config{
    Mode:     "testops",    // Primary mode
    Fallback: "report",     // Fallback to local reporting
    // ... other config
}
```

If the upload to TestOps fails, every collected result is written to the local report instead.

### 8. Configure Logging

The SDK provides flexible logging configuration to control where logs are output:

**File-based configuration:**

```json
{
  "debug": true,
  "logging": {
    "console": true,
    "file": false
  }
}
```

**Environment variables:**

```bash
# Disable console logging
export QASE_LOGGING_CONSOLE=false

# Enable debug mode
export QASE_DEBUG=true
```

**Logging scenarios:**

- **Default**: Both console and file enabled
- **Debug mode**: All logs including debug information
- **File only**: Logs written to file, no console output
- **Console only**: Logs written to console, no file output

Logging can't be turned off completely: when both `console` and `file` are `false`, both stay enabled. The API token is never written to the log.
