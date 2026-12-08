package reporters

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/qase-tms/qase-go/pkg/qase-go/config"
	"github.com/qase-tms/qase-go/pkg/qase-go/domain"
)

type fakeRunClient struct {
	mu           sync.Mutex
	nextID       int64
	createErr    error
	created      []string
	descriptions []string
	startTimes   []time.Time
	completed    []int64
	uploadedRun  []int64
}

func (c *fakeRunClient) CreateRun(ctx context.Context, title, description string, startTime time.Time) (int64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.createErr != nil {
		return 0, c.createErr
	}
	c.nextID++
	c.created = append(c.created, title)
	c.descriptions = append(c.descriptions, description)
	c.startTimes = append(c.startTimes, startTime)
	return 100 + c.nextID, nil
}

func (c *fakeRunClient) CompleteRun(ctx context.Context, runID int64) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.completed = append(c.completed, runID)
	return nil
}

func (c *fakeRunClient) UploadResults(ctx context.Context, runID int64, results []*domain.TestResult) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.uploadedRun = append(c.uploadedRun, runID)
	return nil
}

func runTestConfig(mutate func(*config.RunConfig)) *config.Config {
	cfg := config.NewConfig()
	cfg.Mode = "testops"
	cfg.TestOps.API.Token = "token"
	cfg.TestOps.Project = "DEMO"
	if mutate != nil {
		mutate(&cfg.TestOps.Run)
	}
	return cfg
}

// newRunReporter builds a TestOps reporter whose shared state lives in dir,
// or is disabled when dir is empty.
func newRunReporter(t *testing.T, client *fakeRunClient, cfg *config.Config, stateDir string) *TestOpsReporter {
	t.Helper()
	reporter, err := newTestOpsReporterForConfig(client, cfg)
	if err != nil {
		t.Fatalf("create reporter: %v", err)
	}
	reporter.run.statePath = ""
	if stateDir != "" {
		reporter.run.statePath = filepath.Join(stateDir, "run.json")
		if err := reporter.run.updateState(reporter.run.recordStart); err != nil {
			t.Fatalf("record start: %v", err)
		}
	}
	return reporter
}

func addPassed(t *testing.T, r *TestOpsReporter, title string) {
	t.Helper()
	if err := r.AddResult(CreateSimpleResult(title, domain.StatusPassed)); err != nil {
		t.Fatalf("add result: %v", err)
	}
}

func boolPtr(v bool) *bool { return &v }

func TestTestRun_ConfiguredRunIsUsedAndNotCompletedByDefault(t *testing.T) {
	client := &fakeRunClient{}
	cfg := runTestConfig(func(r *config.RunConfig) { id := int64(42); r.ID = &id })
	reporter := newRunReporter(t, client, cfg, "")
	addPassed(t, reporter, "a")

	if err := reporter.CompleteTestRun(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(client.created) != 0 {
		t.Errorf("created %d runs, want none", len(client.created))
	}
	if fmt.Sprint(client.uploadedRun) != "[42]" {
		t.Errorf("uploaded to %v, want [42]", client.uploadedRun)
	}
	if len(client.completed) != 0 {
		t.Errorf("completed %v, a configured run must stay open unless asked", client.completed)
	}
}

func TestTestRun_ConfiguredRunIsCompletedWhenAsked(t *testing.T) {
	client := &fakeRunClient{}
	cfg := runTestConfig(func(r *config.RunConfig) {
		id := int64(42)
		r.ID = &id
		r.Complete = boolPtr(true)
	})
	reporter := newRunReporter(t, client, cfg, "")
	addPassed(t, reporter, "a")

	if err := reporter.CompleteTestRun(context.Background()); err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(client.completed) != "[42]" {
		t.Errorf("completed %v, want [42]", client.completed)
	}
}

func TestTestRun_CreatesAndCompletesRunWithoutID(t *testing.T) {
	client := &fakeRunClient{}
	cfg := runTestConfig(func(r *config.RunConfig) {
		r.Title = "Nightly"
		r.Description = "from CI"
	})
	reporter := newRunReporter(t, client, cfg, "")
	addPassed(t, reporter, "a")
	addPassed(t, reporter, "b")

	if err := reporter.CompleteTestRun(context.Background()); err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(client.created) != "[Nightly]" || fmt.Sprint(client.descriptions) != "[from CI]" {
		t.Errorf("created %v %v, want one run titled Nightly", client.created, client.descriptions)
	}
	if fmt.Sprint(client.uploadedRun) != "[101]" || fmt.Sprint(client.completed) != "[101]" {
		t.Errorf("uploaded to %v, completed %v, want the created run 101", client.uploadedRun, client.completed)
	}
	for _, result := range reporter.results {
		if result.RunID == nil || *result.RunID != 101 {
			t.Errorf("result %q has run ID %v, want 101", result.Title, result.RunID)
		}
	}
}

func TestTestRun_DefaultTitle(t *testing.T) {
	client := &fakeRunClient{}
	reporter := newRunReporter(t, client, runTestConfig(nil), "")
	addPassed(t, reporter, "a")

	if err := reporter.CompleteTestRun(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(client.created) != 1 || !strings.HasPrefix(client.created[0], "Automated run ") {
		t.Errorf("created %v, want one run with the default title", client.created)
	}
}

func TestTestRun_CompleteFalseLeavesCreatedRunOpen(t *testing.T) {
	client := &fakeRunClient{}
	cfg := runTestConfig(func(r *config.RunConfig) { r.Complete = boolPtr(false) })
	reporter := newRunReporter(t, client, cfg, "")
	addPassed(t, reporter, "a")

	if err := reporter.CompleteTestRun(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(client.created) != 1 || len(client.completed) != 0 {
		t.Errorf("created %v, completed %v, want one open run", client.created, client.completed)
	}
}

func TestTestRun_NoResultsCreatesNoRun(t *testing.T) {
	client := &fakeRunClient{}
	reporter := newRunReporter(t, client, runTestConfig(nil), t.TempDir())
	if err := reporter.StartTestRun(context.Background()); err != nil {
		t.Fatal(err)
	}

	if err := reporter.CompleteTestRun(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(client.created) != 0 || len(client.completed) != 0 {
		t.Errorf("created %v, completed %v, want nothing", client.created, client.completed)
	}
}

// Packages of one `go test ./...` run as separate binaries; they must share
// one run, completed only when the last of them finishes.
func TestTestRun_PackagesShareOneRunCompletedByTheLast(t *testing.T) {
	client := &fakeRunClient{}
	dir := t.TempDir()
	cfg := runTestConfig(nil)
	first := newRunReporter(t, client, cfg, dir)
	second := newRunReporter(t, client, cfg, dir)
	ctx := context.Background()

	for _, r := range []*TestOpsReporter{first, second} {
		if err := r.StartTestRun(ctx); err != nil {
			t.Fatal(err)
		}
	}
	addPassed(t, first, "a")
	addPassed(t, second, "b")

	if err := first.CompleteTestRun(ctx); err != nil {
		t.Fatal(err)
	}
	if len(client.completed) != 0 {
		t.Fatalf("run completed while another package was still running: %v", client.completed)
	}
	if err := second.CompleteTestRun(ctx); err != nil {
		t.Fatal(err)
	}

	if len(client.created) != 1 {
		t.Errorf("created %d runs, want 1", len(client.created))
	}
	if fmt.Sprint(client.uploadedRun) != "[101 101]" {
		t.Errorf("uploaded to %v, want both packages in run 101", client.uploadedRun)
	}
	if fmt.Sprint(client.completed) != "[101]" {
		t.Errorf("completed %v, want run 101 once", client.completed)
	}
}

// The run is created after the tests, so it must be backdated to the earliest
// package start: Qase rejects results that start before their run.
func TestTestRun_SharedRunStartsAtTheEarliestPackageStart(t *testing.T) {
	client := &fakeRunClient{}
	dir := t.TempDir()
	cfg := runTestConfig(nil)
	early := time.Now().Add(-time.Minute).Truncate(time.Millisecond)

	creator := newRunReporter(t, client, cfg, dir)
	earlier, err := newTestOpsReporterForConfig(client, cfg)
	if err != nil {
		t.Fatal(err)
	}
	earlier.run.statePath = filepath.Join(dir, "run.json")
	earlier.run.startedAt = early
	if err := earlier.run.updateState(earlier.run.recordStart); err != nil {
		t.Fatal(err)
	}

	addPassed(t, creator, "a")
	if err := creator.CompleteTestRun(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(client.startTimes) != 1 || !client.startTimes[0].Equal(early) {
		t.Errorf("run start = %v, want the earliest package start %v", client.startTimes, early)
	}
}

func TestTestRun_ConcurrentPackagesCreateOneRun(t *testing.T) {
	client := &fakeRunClient{}
	dir := t.TempDir()
	cfg := runTestConfig(nil)
	ctx := context.Background()

	const packages = 8
	reporters := make([]*TestOpsReporter, packages)
	for i := range reporters {
		reporters[i] = newRunReporter(t, client, cfg, dir)
		if err := reporters[i].StartTestRun(ctx); err != nil {
			t.Fatal(err)
		}
		addPassed(t, reporters[i], fmt.Sprintf("test %d", i))
	}

	var wg sync.WaitGroup
	errs := make(chan error, packages)
	for _, r := range reporters {
		wg.Add(1)
		go func(r *TestOpsReporter) {
			defer wg.Done()
			errs <- r.CompleteTestRun(ctx)
		}(r)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}

	if len(client.created) != 1 {
		t.Errorf("created %d runs, want 1", len(client.created))
	}
	if fmt.Sprint(client.completed) != "[101]" {
		t.Errorf("completed %v, want run 101 once", client.completed)
	}
}

func TestTestRun_FailedCreationDoesNotBlockOtherPackages(t *testing.T) {
	client := &fakeRunClient{createErr: errors.New("forbidden")}
	dir := t.TempDir()
	cfg := runTestConfig(nil)
	ctx := context.Background()
	first := newRunReporter(t, client, cfg, dir)
	second := newRunReporter(t, client, cfg, dir)
	for _, r := range []*TestOpsReporter{first, second} {
		if err := r.StartTestRun(ctx); err != nil {
			t.Fatal(err)
		}
	}
	addPassed(t, first, "a")
	addPassed(t, second, "b")

	if err := first.CompleteTestRun(ctx); err == nil || !strings.Contains(err.Error(), "forbidden") {
		t.Fatalf("err = %v, want the creation error so the fallback can take over", err)
	}

	client.mu.Lock()
	client.createErr = nil
	client.mu.Unlock()
	if err := second.CompleteTestRun(ctx); err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(client.uploadedRun) != "[101]" || fmt.Sprint(client.completed) != "[101]" {
		t.Errorf("uploaded %v, completed %v: the second package must create, use and complete its run", client.uploadedRun, client.completed)
	}
}

func TestSharedRunStatePath(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Skip(err)
	}
	workDir := filepath.Dir(filepath.Dir(exe))
	path := sharedRunStatePath(runTestConfig(nil))

	if !strings.HasPrefix(filepath.Base(workDir), "go-build") {
		if path != "" {
			t.Errorf("outside go test the run is not shared, got %q", path)
		}
		return
	}
	if filepath.Dir(path) != workDir {
		t.Errorf("state path %q is not in the go test work directory %q", path, workDir)
	}
	other := runTestConfig(nil)
	other.TestOps.Project = "OTHER"
	if sharedRunStatePath(other) == path {
		t.Error("different projects must not share a run")
	}
}
