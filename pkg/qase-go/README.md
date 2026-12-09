# Qase Go SDK

[![Go Report Card](https://goreportcard.com/badge/github.com/qase-tms/qase-go)](https://goreportcard.com/report/github.com/qase-tms/qase-go)
[![Go Reference](https://pkg.go.dev/badge/github.com/qase-tms/qase-go/pkg/qase-go.svg)](https://pkg.go.dev/github.com/qase-tms/qase-go/pkg/qase-go)

Qase Go SDK provides comprehensive tools for integrating Go applications with Qase TestOps. The SDK includes domain models, reporters, and testing utilities for seamless test result reporting.

## Features

- **Simple Integration**: Easy setup with minimal configuration
- **Flexible Reporting**: Support for TestOps and local file reporting
- **Assertions**: `qase.Equal`, `qase.True` and other wrappers around [testify/assert](https://pkg.go.dev/github.com/stretchr/testify/assert)
- **Test Organization**: Suite management and test metadata support
- **Configuration Management**: Environment-based configuration with fallback support
- **Status Mapping**: Transform test result statuses through configuration

## Installation

```bash
go get github.com/qase-tms/qase-go/pkg/qase-go
```

**⚠️ Important**: Results are sent from `TestMain`, so add it to each test package. Without it, results are never sent and the reporter logs a warning. See the [Quick Start](#quick-start) section below.

## Quick Start

### Basic Usage

**Important**: Add `TestMain` to each package. It sends the results collected in that package after its tests finish:

```go
package main

import (
    "testing"
    "github.com/qase-tms/qase-go/pkg/qase-go/qase"
)

// TestMain ensures that results are sent for this package
func TestMain(m *testing.M) {
    qase.TestMainForPackage(m)
}

func TestMyFeature(t *testing.T) {
    qase.Test(t, qase.TestMetadata{
        Title:       "My Feature Test",
        Description: "Testing my feature functionality",
    }, func() {
        // Your test logic here
        qase.True(t, true, "This should pass")
    })
}
```

### Configuration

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
  "statusMapping": {
    "invalid": "failed",
    "skipped": "passed"
  },
  "testops": {
    "api": {
      "token": "your-api-token",
      "host": "qase.io"
    },
    "project": "your-project-code",
    "run": {
      "title": "Nightly regression"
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

`statusFilter` lists the statuses that are **not** sent to TestOps. The example above sends every result except skipped ones.

### TestMain Setup

Add this to each package so that its results are sent:

```go
// TestMain ensures that results are sent for this package
func TestMain(m *testing.M) {
    qase.TestMainForPackage(m)
}
```

Or use environment variables:

```bash
export QASE_MODE=testops
export QASE_TESTOPS_API_TOKEN=your-api-token
export QASE_TESTOPS_API_HOST=qase.io  # eu.qase.io for the EU cluster
export QASE_TESTOPS_PROJECT=your-project-code
```

### Linking Results to Test Cases

Set `QaseIDs` to link a result to existing test cases in your Qase project:

```go
qase.Test(t, qase.TestMetadata{
    Title:   "Login with valid credentials",
    QaseIDs: []int64{42},
}, func() {
    // Test logic
})
```

Without `QaseIDs`, the result is linked by its suite path and title.

### How Results Are Reported

| What happens in the test | Status in Qase | `go test` |
|---|---|---|
| The test body returns normally | `passed` | PASS |
| `t.Error`, `t.Fatal` or a failed assertion | `failed` | FAIL |
| `t.Skip` | `skipped` | SKIP |
| The test body panics | `invalid`, with the panic and its stacktrace | FAIL; the remaining tests still run |
| `TestMetadata.Ignore` is `true` | not reported | SKIP; the test body does not run, even in `off` mode |

A step gets its own status: `failed` when it fails or panics, `skipped` when it calls `t.Skip`, otherwise `passed`.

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

### Running Tests

**Note**: Make sure you have added `TestMain` to each package before running tests.

#### Test Runs

Without a run ID, the reporter creates a test run, sends the results to it and completes it (Go reporter 1.3.0 or later). Set the title with `testops.run.title` or `QASE_TESTOPS_RUN_TITLE`; the default is `Automated run <date and time>`.

`go test ./...` starts a separate test binary for each package. All packages of one `go test` invocation report to the same run, and the run is completed when the last package with `qase.TestMainForPackage` finishes. If packages run one after another, the run can be completed before a later package sends its results; Qase still adds those results to the run. Test binaries started outside `go test` (for example, built with `go test -c`) each create their own run.

To report to an existing run, set its ID with `testops.run.id` or `QASE_TESTOPS_RUN_ID`. The reporter does not complete a run given by ID unless `testops.run.complete` is `true`, because other jobs may still report to it. Set `testops.run.complete` to `false` to leave a created run open.

#### Using an Existing Test Run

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
qasectl testops run create --project PROJ --token <token> --title "Test Run 1"
```

Pass its ID as `QASE_TESTOPS_RUN_ID`. When all jobs have reported, complete the run using:

**cURL:**

```bash
curl --request POST \
     --url https://api.qase.io/v1/run/DEMO/1/complete \
     --header 'Token: YOUR_TOKEN' \
     --header 'accept: application/json'
```

**qasectl CLI:**

```bash
qasectl testops run complete --project PROJ --token <token> --id 1
```

**GitHub Actions:**

If you're using GitHub, we provide ready-to-use actions:

- [Create test runs](https://github.com/qase-tms/gh-actions/run-create)
- [Complete test runs](https://github.com/qase-tms/gh-actions/run-complete)

#### Test Execution

```bash
# Run tests with reporting
go test ./...

# Run specific test
go test -run TestMyFeature ./...

# Run with verbose output
go test -v ./...
```

## Configuration Options

| Environment Variable | Description | Default |
|---------------------|-------------|---------|
| `QASE_MODE` | Reporting mode: `testops`, `report`, or `off` | `off` |
| `QASE_FALLBACK` | Fallback mode if main mode fails | `off` |
| `QASE_DEBUG` | Enable debug logging | `false` |
| `QASE_ENVIRONMENT` | Environment name. Not used by the Go reporter yet | - |
| `QASE_CAPTURE_LOGS` | Capture test logs. Not used by the Go reporter yet | `false` |
| `QASE_TESTOPS_API_TOKEN` | Qase API token | - |
| `QASE_TESTOPS_PROJECT` | Project code | - |
| `QASE_TESTOPS_RUN_ID` | ID of an existing test run. Without it, the reporter creates a run | - |
| `QASE_TESTOPS_RUN_TITLE` | Title of a run the reporter creates | `Automated run <date and time>` |
| `QASE_TESTOPS_RUN_DESCRIPTION` | Description of a run the reporter creates | - |
| `QASE_TESTOPS_RUN_COMPLETE` | Complete the run after the results are sent | `true` for a created run, `false` for a run given by ID |
| `QASE_TESTOPS_API_HOST` | API host: `qase.io`, `eu.qase.io` for the EU cluster, or an enterprise host such as `example.qase.io` | `qase.io` |
| `QASE_TESTOPS_DEFECT` | Auto-create defects for failed tests. Not used by the Go reporter yet | `false` |
| `QASE_TESTOPS_BATCH_SIZE` | Batch size for result uploads (max `200`, larger values are clamped) | `100` |
| `QASE_TESTOPS_STATUS_FILTER` | Comma-separated list of statuses that are not sent to TestOps | - |
| `QASE_STATUS_MAPPING` | Status mapping in format "from=to,from2=to2" | - |
| `QASE_REPORT_DRIVER` | Report driver. Only `local` exists | `local` |
| `QASE_REPORT_CONNECTION_PATH` | Local report path | `./build/qase-report` |
| `QASE_REPORT_CONNECTION_FORMAT` | Report format. Only `json` is written | `json` |
| `QASE_LOGGING_CONSOLE` | Enable console logging | `true` |
| `QASE_LOGGING_FILE` | Enable file logging | `true` |

Logging can't be turned off completely: when both `QASE_LOGGING_CONSOLE` and `QASE_LOGGING_FILE` are `false`, both stay enabled. The API token is never written to the log.

## Documentation

For detailed documentation and advanced usage examples, see:

- [Usage Guide](docs/usage.md) - Comprehensive usage documentation
- [API Reference](https://pkg.go.dev/github.com/qase-tms/qase-go/pkg/qase-go) - Go package documentation

## License

This project is licensed under the MIT License - see the [LICENSE](../../LICENSE) file for details.
