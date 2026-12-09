# qase-go@1.4.0

## What's new

Tests wrapped in `qase.Test` can run in parallel and be nested:

- With `t.Parallel()`, each test reports its own result, steps, messages and attachments. Previously the steps of all running tests went to one of them, and the rest were reported without steps
- A `qase.Test` inside a `t.Run` subtest reports its own result, and the enclosing test keeps its steps. Previously the enclosing test lost the steps added after the subtest
- A `qase.Step` in a `t.Run` subtest without its own `qase.Test` is added to the enclosing test
- New `qase.AddMessageT`, `qase.AddAttachmentsT` and `qase.AttachContentT` take the test's `*testing.T`. `qase.AddMessage`, `qase.AddAttachments` and `qase.AttachContent` keep working in tests that don't run in parallel; while several tests run in parallel they are ignored with a warning, because they can't tell which test is calling them

# qase-go@1.3.0

## What's new

The reporter creates a test run when no run ID is configured, as the other Qase reporters do:

- Without `testops.run.id` / `QASE_TESTOPS_RUN_ID`, the reporter creates a run, sends the results to it and completes it. Previously `testops` mode refused to start without a run ID
- All packages of one `go test ./...` invocation report to the same run. It is completed when the last package with `qase.TestMainForPackage` finishes
- New options: `testops.run.title` / `QASE_TESTOPS_RUN_TITLE` (default `Automated run <date and time>`), `testops.run.description` / `QASE_TESTOPS_RUN_DESCRIPTION` and `testops.run.complete` / `QASE_TESTOPS_RUN_COMPLETE`
- A run given by ID is still not completed, unless `testops.run.complete` is `true`
- `config.Validate` no longer requires a run ID in `testops` mode; it rejects a run ID that is zero or negative
- `testops` mode without an API token or project code now fails when the reporter starts, so `fallback` takes over at once instead of after the upload fails

## What's fixed

- A result sent in the same second as its test started is no longer rejected with HTTP 422. The reporter used to move the start time of such a result one second back, which could put it before the start of a run created just before the tests

# qase-go@1.2.3

## What's fixed

Results now reach Qase as they happened, and the API token no longer reaches the logs:

- A test that calls `t.Skip` inside `qase.Test` is reported as `skipped`. It used to be reported as `passed`
- A panic inside `qase.Test` or `qase.TestWithSteps` is reported as `invalid` **and now fails the Go test**. It used to be recovered silently, so `go test` showed PASS. The remaining tests still run and their results are still sent. If you relied on a panicking test passing, it now fails
- A step's status reflects the step itself: `failed` when it fails or panics, `skipped` when it calls `t.Skip`. Previously every step after the first failure was marked `failed`, and a step that panicked was marked `passed`. A panic in a nested step keeps the stacktrace of the place it happened
- Group parameter values are sent in `params`, and their names go to `param_groups` as one group. Previously the values were dropped and every name became its own group. The local report writes `param_groups` too
- When the upload to TestOps fails and `fallback` is `report`, the local report contains every collected result. It used to be written empty
- The configuration logged at start-up shows `***` instead of the API token
- An invalid `statusMapping` entry is ignored with a warning, and the valid entries still apply. Previously one invalid entry disabled reporting altogether
- Calls to the Qase API are retried up to 3 times with backoff on network errors and on HTTP 429, 502, 503 and 504, and time out after 5 minutes. Previously one transient error lost the whole upload and a hung connection blocked the test run indefinitely
- Packages running in parallel under `go test ./...` in `report` mode no longer overwrite each other's totals in `run.json`
- A test package without `TestMain` gets a warning that its results will not be sent
- `qase.TestWithSteps` no longer panics on `AddStep` when reporting is off
- `mode: off` no longer logs an error on every run, and a configuration validation warning is no longer lost before logging starts
- `CoreReporter.GetResults` returns the collected results instead of an empty list
- `reporters.CreateSimpleResult` and `reporters.CreateStep` set timestamps in milliseconds, like the rest of the reporter

## Documentation

- The README and usage guide describe how each test outcome is reported, how to link results to test cases with `QaseIDs`, and that tests wrapped in `qase.Test` must not call `t.Parallel()`
- `statusFilter` examples now show that it lists statuses to exclude
- Options that the Go reporter accepts but does not use yet (`environment`, `captureLogs`, `testops.defect`, `report.driver`) are marked as such, and the report format is documented as JSON only
- Fixed the `qasectl` commands, the `AttachContent` MIME type example, a status mapping example that didn't compile, and the API reference link
- Removed claims about assertion error details and turning logging off, which the reporter does not do

# qase-go@1.2.2

## What's fixed

A non-default `testops.api.host` / `QASE_TESTOPS_API_HOST` now reaches the right Qase cluster:

- `eu.qase.io` resolves to `https://api-eu.qase.io/v1` and `/v2`, and an enterprise host such as `example.qase.io` to `https://api-example.qase.io/v1` and `/v2`, as in the other Qase reporters. Previously the reporter called `https://api.<host>` — a hostname that does not exist, without the API version in the path
- `ClientConfig.BaseURL` is now the API origin without a version (e.g. `https://api-eu.qase.io`); `NewV1Client` and `NewV2Client` append `/v1` and `/v2` themselves

# qase-go@1.2.1

## What's fixed

Result uploads are no longer rejected or lost silently:

- Batch size is clamped to 200, the maximum the bulk results endpoint accepts — a larger configured value used to make every upload fail with a non-retryable HTTP 413
- Added `DefaultBatchSize` and `MaxBatchSize` constants and a `Config.GetBatchSize()` accessor that applies the limit
- Clamping of an oversized `testops.batch.size` / `QASE_TESTOPS_BATCH_SIZE` is reported in the log
- A partial upload failure now logs how many results were lost and returns an error carrying the same counts, instead of returning `nil` and reporting the number only at debug level
- Removed the dead fallback to a batch size of 50 that contradicted the documented default of 100
- Updated API v1 client dependency to v1.2.13 and API v2 client dependency to v1.1.8

# qase-go@1.2.0

## What's new

Added Tags support for test cases:

- Added `Tags` field to `TestMetadata` struct for specifying tags on tests
- Added `Tags` field to `TestResult` domain model with `AddTags()` method
- Tags are sent to Qase API as comma-separated string in `ResultCreateFields.Tags`
- Support for tags via `Fields` map (`Fields: map[string]string{"tags": "smoke,regression"}`)
- Duplicate tags are automatically removed
- Updated API v2 client dependency to v1.1.7

# qase-go@1.1.0

## What's new

Unified HostData model to align field names across all Qase reporter languages:

- Added `Language`, `PackageManager` fields
- Consolidated `Framework`/`FrameworkVersion` into single `Framework` field (version only)
- Consolidated `Reporter`/`ReporterVersion` into single `Reporter` field (version only)
- Renamed `APIClientV1`/`APIClientV2` to `ApiClientV1`/`ApiClientV2` for cross-language consistency
- Added `Release` (OS kernel version via `uname -r`) and `Version` (detailed OS version) fields
- X-Platform header now uses `hostData.Language` instead of `runtime.Version()`
- Reporter and framework names are hardcoded in header builders, not stored in HostData
