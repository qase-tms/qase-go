package reporters

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/qase-tms/qase-go/pkg/qase-go/config"
	"github.com/qase-tms/qase-go/pkg/qase-go/logging"
)

const (
	// Run creation happens under the shared lock, so it must finish well
	// before other processes treat the lock as stale.
	runCreateTimeout = time.Minute
	runLockTimeout   = 3 * time.Minute
)

// runClient creates and completes test runs in the configured project.
type runClient interface {
	CreateRun(ctx context.Context, title, description string, startTime time.Time) (int64, error)
	CompleteRun(ctx context.Context, runID int64) error
}

// runState is shared by the test binaries of one `go test` invocation.
type runState struct {
	RunID  int64 `json:"run_id"`
	Active int   `json:"active"`
	// StartedAt is the earliest start of the binaries, in Unix milliseconds.
	// The run is created at the end, and Qase rejects results that start
	// before their run.
	StartedAt int64 `json:"started_at"`
}

// testRun resolves the run results go to: the configured one, or one the
// reporter creates. `go test ./...` starts one binary per package, so binaries
// of the same invocation share the created run through a state file.
type testRun struct {
	client     runClient
	cfg        config.RunConfig
	statePath  string
	startedAt  time.Time
	mu         sync.Mutex
	id         int64
	registered bool
}

func newTestRun(client runClient, cfg *config.Config) *testRun {
	r := &testRun{client: client, cfg: cfg.TestOps.Run, startedAt: time.Now()}
	if r.cfg.ID != nil {
		r.id = *r.cfg.ID
		return r
	}
	r.statePath = sharedRunStatePath(cfg)
	if r.statePath != "" {
		// Recorded for every binary, including ones without qase.TestMain,
		// so the shared run starts before any of their results.
		if err := r.updateState(r.recordStart); err != nil {
			logging.Warn("Warning: failed to record the start in the shared test run: %v", err)
		}
	}
	return r
}

func (r *testRun) recordStart(s *runState) error {
	if started := r.startedAt.UnixMilli(); s.StartedAt == 0 || started < s.StartedAt {
		s.StartedAt = started
	}
	return nil
}

// sharedRunStatePath returns a path inside the go-build work directory that
// `go test` creates per invocation and removes on exit. Binaries run outside
// it (go test -c, Bazel) get no shared state and create a run each.
func sharedRunStatePath(cfg *config.Config) string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	workDir := filepath.Dir(filepath.Dir(exe))
	if !strings.HasPrefix(filepath.Base(workDir), "go-build") {
		return ""
	}
	sum := sha256.Sum256([]byte(cfg.TestOps.API.Host + "\x00" + cfg.TestOps.Project))
	return filepath.Join(workDir, fmt.Sprintf("qase-run-%x.json", sum[:8]))
}

// knownID returns the run ID if it is already known without an API call.
func (r *testRun) knownID() int64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.id
}

// begin counts this binary as running, so the shared run is not completed
// while it still has results to send.
func (r *testRun) begin() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.statePath == "" || r.registered {
		return nil
	}
	err := r.updateState(func(s *runState) error {
		s.Active++
		return nil
	})
	if err == nil {
		r.registered = true
	}
	return err
}

// resolve returns the run ID, creating the run on first use.
func (r *testRun) resolve(ctx context.Context) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.id != 0 {
		return r.id, nil
	}
	if r.statePath == "" {
		id, err := r.create(ctx, r.startedAt)
		if err != nil {
			return 0, err
		}
		r.id = id
		return id, nil
	}
	err := r.updateState(func(s *runState) error {
		if s.RunID == 0 {
			_ = r.recordStart(s)
			id, err := r.create(ctx, time.UnixMilli(s.StartedAt))
			if err != nil {
				return err
			}
			s.RunID = id
		}
		r.id = s.RunID
		return nil
	})
	return r.id, err
}

// finish completes the run if this binary is the last one using it.
func (r *testRun) finish(ctx context.Context) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.cfg.ID != nil {
		if r.cfg.Complete != nil && *r.cfg.Complete {
			return r.client.CompleteRun(ctx, r.id)
		}
		return nil
	}

	runID, last := r.id, true
	if r.statePath != "" {
		err := r.updateState(func(s *runState) error {
			if r.registered {
				s.Active--
				r.registered = false
			}
			runID = s.RunID
			last = s.Active <= 0
			return nil
		})
		if err != nil {
			return err
		}
	}
	if runID == 0 || !last || (r.cfg.Complete != nil && !*r.cfg.Complete) {
		return nil
	}
	if err := r.client.CompleteRun(ctx, runID); err != nil {
		return err
	}
	logging.Info("Completed test run %d", runID)
	return nil
}

func (r *testRun) create(ctx context.Context, startTime time.Time) (int64, error) {
	title := r.cfg.Title
	if title == "" {
		title = "Automated run " + time.Now().Format("2006-01-02 15:04:05")
	}
	ctx, cancel := context.WithTimeout(ctx, runCreateTimeout)
	defer cancel()
	id, err := r.client.CreateRun(ctx, title, r.cfg.Description, startTime)
	if err != nil {
		return 0, fmt.Errorf("failed to create test run: %w", err)
	}
	logging.Info("Created test run %d", id)
	return id, nil
}

func (r *testRun) updateState(update func(*runState) error) error {
	unlock, err := lockFileWithin(r.statePath+".lock", runLockTimeout)
	if err != nil {
		return err
	}
	defer unlock()

	var state runState
	data, err := os.ReadFile(r.statePath)
	switch {
	case err == nil:
		if err := json.Unmarshal(data, &state); err != nil {
			return fmt.Errorf("failed to read shared run state %s: %w", r.statePath, err)
		}
	case !os.IsNotExist(err):
		return err
	}

	if err := update(&state); err != nil {
		return err
	}
	data, err = json.Marshal(state)
	if err != nil {
		return err
	}
	return writeFileAtomic(r.statePath, data)
}
