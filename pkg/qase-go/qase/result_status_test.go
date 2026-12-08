package qase

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/qase-tms/qase-go/pkg/qase-go/config"
	"github.com/qase-tms/qase-go/pkg/qase-go/domain"
)

const scenarioEnv = "QASE_GO_TEST_SCENARIO"

// Scenarios run inside a child test binary because several of them must fail
// the inner test, which would otherwise fail this package's own run.
var scenarios = map[string]func(t *testing.T){
	"pass": func(t *testing.T) {
		Test(t, TestMetadata{Title: "pass"}, func() {})
	},
	"fail": func(t *testing.T) {
		Test(t, TestMetadata{Title: "fail"}, func() { t.Error("assertion failed") })
	},
	"skip": func(t *testing.T) {
		Test(t, TestMetadata{Title: "skip"}, func() { t.Skip("not today") })
	},
	"panic": func(t *testing.T) {
		Test(t, TestMetadata{Title: "panic"}, func() { panic("boom") })
	},
	"panic-with-steps": func(t *testing.T) {
		TestWithSteps(t, TestMetadata{Title: "panic-with-steps"}, func(b *TestStepBuilder) { panic("boom") })
	},
	"steps": func(t *testing.T) {
		Test(t, TestMetadata{Title: "steps"}, func() {
			Step(t, StepMetadata{Name: "fails"}, func() { t.Error("step assertion failed") })
			Step(t, StepMetadata{Name: "passes after a failure"}, func() {})
		})
	},
	"step-panic": func(t *testing.T) {
		Test(t, TestMetadata{Title: "step-panic"}, func() {
			Step(t, StepMetadata{Name: "outer"}, func() {
				Step(t, StepMetadata{Name: "inner"}, func() { panic("step boom") })
			})
		})
	},
	"step-fatal": func(t *testing.T) {
		Test(t, TestMetadata{Title: "step-fatal"}, func() {
			Step(t, StepMetadata{Name: "fatal"}, func() { t.Fatal("stop") })
		})
	},
	"step-skip": func(t *testing.T) {
		Test(t, TestMetadata{Title: "step-skip"}, func() {
			Step(t, StepMetadata{Name: "skips"}, func() { t.Skip("not today") })
		})
	},
}

type scenarioStep struct {
	Name   string         `json:"name"`
	Status string         `json:"status"`
	Stack  bool           `json:"stack"`
	Steps  []scenarioStep `json:"steps"`
}

type scenarioResult struct {
	Status  string         `json:"status"`
	Message string         `json:"message"`
	Stack   string         `json:"stack"`
	Steps   []scenarioStep `json:"steps"`
}

func toScenarioSteps(steps []domain.TestStep) []scenarioStep {
	out := make([]scenarioStep, 0, len(steps))
	for _, s := range steps {
		out = append(out, scenarioStep{
			Name:   s.Data.Action,
			Status: string(s.Execution.Status),
			Stack:  s.Execution.Stacktrace != nil,
			Steps:  toScenarioSteps(s.Steps),
		})
	}
	return out
}

func TestScenarioHelper(t *testing.T) {
	name := os.Getenv(scenarioEnv)
	if name == "" {
		t.Skip("runs only as a child process of the scenario tests")
	}

	cfg := config.NewConfig()
	cfg.Mode = config.MODE_REPORT
	cfg.Report.Connection.Local.Path = t.TempDir()
	if err := InitializeGlobalWithConfig(cfg); err != nil {
		t.Fatalf("init reporter: %v", err)
	}

	t.Run("inner", scenarios[name])

	for _, r := range GetReporter().GetResults() {
		out := scenarioResult{Status: string(r.Execution.Status), Steps: toScenarioSteps(r.Steps)}
		if r.Message != nil {
			out.Message = *r.Message
		}
		if r.Execution.Stacktrace != nil {
			out.Stack = *r.Execution.Stacktrace
		}
		data, _ := json.Marshal(out)
		fmt.Printf("SCENARIO_RESULT %s\n", data)
	}
}

type scenarioRun struct {
	output      string
	innerFailed bool
	result      scenarioResult
}

func runScenario(t *testing.T, name string) scenarioRun {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestScenarioHelper$", "-test.v", "-test.count=1")
	cmd.Env = append(os.Environ(), scenarioEnv+"="+name, "QASE_MODE=off")
	out, _ := cmd.CombinedOutput()
	output := string(out)

	run := scenarioRun{
		output:      output,
		innerFailed: strings.Contains(output, "--- FAIL: TestScenarioHelper/inner"),
	}
	var found int
	for _, line := range strings.Split(output, "\n") {
		if data := strings.TrimPrefix(line, "SCENARIO_RESULT "); data != line {
			found++
			if err := json.Unmarshal([]byte(data), &run.result); err != nil {
				t.Fatalf("parse scenario result %q: %v", data, err)
			}
		}
	}
	if found != 1 {
		t.Fatalf("scenario %q reported %d results, want 1; output:\n%s", name, found, output)
	}
	return run
}

func TestResultStatus_PassFailSkip(t *testing.T) {
	tests := []struct {
		scenario    string
		status      domain.TestResultStatus
		innerFailed bool
	}{
		{"pass", domain.StatusPassed, false},
		{"fail", domain.StatusFailed, true},
		{"skip", domain.StatusSkipped, false},
	}
	for _, tt := range tests {
		t.Run(tt.scenario, func(t *testing.T) {
			run := runScenario(t, tt.scenario)
			if run.result.Status != string(tt.status) {
				t.Errorf("status = %q, want %q", run.result.Status, tt.status)
			}
			if run.innerFailed != tt.innerFailed {
				t.Errorf("go test failed = %v, want %v; output:\n%s", run.innerFailed, tt.innerFailed, run.output)
			}
		})
	}
}

func TestResultStatus_PanicFailsGoTestAndIsReportedInvalid(t *testing.T) {
	for _, scenario := range []string{"panic", "panic-with-steps"} {
		t.Run(scenario, func(t *testing.T) {
			run := runScenario(t, scenario)
			if run.result.Status != string(domain.StatusInvalid) {
				t.Errorf("status = %q, want invalid", run.result.Status)
			}
			if !run.innerFailed {
				t.Errorf("a panicking test must fail go test; output:\n%s", run.output)
			}
			if !strings.Contains(run.result.Message, "panic: boom") {
				t.Errorf("message = %q, want it to name the panic", run.result.Message)
			}
			if !strings.Contains(run.result.Stack, "result_status_test.go") {
				t.Errorf("stacktrace does not point at the panic site:\n%s", run.result.Stack)
			}
		})
	}
}

func TestStepStatus_ReflectsTheStepItself(t *testing.T) {
	run := runScenario(t, "steps")
	steps := run.result.Steps
	if len(steps) != 2 {
		t.Fatalf("got %d steps, want 2: %+v", len(steps), steps)
	}
	if steps[0].Status != string(domain.StepStatusFailed) {
		t.Errorf("failing step status = %q, want failed", steps[0].Status)
	}
	if steps[1].Status != string(domain.StepStatusPassed) {
		t.Errorf("step after a failed one = %q, want passed", steps[1].Status)
	}
	if run.result.Status != string(domain.StatusFailed) {
		t.Errorf("result status = %q, want failed", run.result.Status)
	}
}

func TestStepStatus_PanicInNestedStep(t *testing.T) {
	run := runScenario(t, "step-panic")
	if run.result.Status != string(domain.StatusInvalid) {
		t.Errorf("result status = %q, want invalid", run.result.Status)
	}
	if !run.innerFailed {
		t.Errorf("a panic in a step must fail go test; output:\n%s", run.output)
	}
	if !strings.Contains(run.result.Message, "panic: step boom") {
		t.Errorf("message = %q, want the original panic value", run.result.Message)
	}
	if !strings.Contains(run.result.Stack, "result_status_test.go") {
		t.Errorf("stacktrace lost the panic site:\n%s", run.result.Stack)
	}
	steps := run.result.Steps
	if len(steps) != 1 || len(steps[0].Steps) != 1 {
		t.Fatalf("want outer step with one inner step, got %+v", steps)
	}
	if steps[0].Status != string(domain.StepStatusFailed) || steps[0].Steps[0].Status != string(domain.StepStatusFailed) {
		t.Errorf("steps on the panic path must be failed: %+v", steps)
	}
	if !steps[0].Steps[0].Stack {
		t.Error("the step that panicked has no stacktrace")
	}
}

func TestStepStatus_FatalAndSkipInsideStep(t *testing.T) {
	tests := []struct {
		scenario   string
		stepStatus domain.StepStatus
		status     domain.TestResultStatus
	}{
		{"step-fatal", domain.StepStatusFailed, domain.StatusFailed},
		{"step-skip", domain.StepStatusSkipped, domain.StatusSkipped},
	}
	for _, tt := range tests {
		t.Run(tt.scenario, func(t *testing.T) {
			run := runScenario(t, tt.scenario)
			if len(run.result.Steps) != 1 || run.result.Steps[0].Status != string(tt.stepStatus) {
				t.Errorf("steps = %+v, want one %s step", run.result.Steps, tt.stepStatus)
			}
			if run.result.Status != string(tt.status) {
				t.Errorf("result status = %q, want %q", run.result.Status, tt.status)
			}
		})
	}
}

func TestTestWithSteps_ReportingOffDoesNotPanic(t *testing.T) {
	saved := reporter
	reporter = nil
	defer func() { reporter = saved }()

	TestWithSteps(t, TestMetadata{Title: "off"}, func(b *TestStepBuilder) {
		b.AddStep("step", domain.StepStatusPassed)
		b.AddStepWithData("step with data", domain.StepStatusPassed, map[string]interface{}{"text": "x"})
	})
}

func TestRedactedConfig_HidesToken(t *testing.T) {
	cfg := config.NewConfig()
	cfg.TestOps.API.Token = "secret-token-value"

	data, err := json.Marshal(redactedConfig(cfg))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if strings.Contains(string(data), "secret-token-value") {
		t.Errorf("token leaked into the logged config: %s", data)
	}
	if cfg.TestOps.API.Token != "secret-token-value" {
		t.Error("redacting must not change the config in use")
	}
}

func TestHasTestMainFrame_FalseWithoutTestMain(t *testing.T) {
	// This package's tests have no TestMain.
	if hasTestMainFrame() {
		t.Error("detected a TestMain that does not exist")
	}
}
