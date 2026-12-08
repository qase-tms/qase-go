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
      "id": 123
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
export QASE_TESTOPS_RUN_ID=123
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

The reporter keeps one current test per package, so tests wrapped in `qase.Test` must not call `t.Parallel()`, and `qase.Test` calls must not be nested.

### Running Tests

**Note**: Make sure you have added `TestMain` to each package before running tests.

**Important**: The reporter does not create or complete test runs automatically. You must specify an existing test run ID in your configuration.

On the EU cluster, use `https://api-eu.qase.io` in place of `https://api.qase.io` in the cURL examples below, and add `--api-host api-eu.qase.io` to the qasectl commands.

#### Creating Test Runs

You can create test runs using:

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

#### Completing Test Runs

You can complete test runs using:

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
| `QASE_TESTOPS_RUN_ID` | ID of an existing test run. Required in `testops` mode | - |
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
