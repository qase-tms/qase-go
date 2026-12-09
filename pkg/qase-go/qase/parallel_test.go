package qase

import (
	"flag"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/qase-tms/qase-go/pkg/qase-go/config"
	"github.com/qase-tms/qase-go/pkg/qase-go/domain"
)

func useMemoryReporter(t *testing.T) {
	t.Helper()
	saved := reporter
	cfg := config.NewConfig()
	cfg.Mode = config.MODE_REPORT
	cfg.Report.Connection.Local.Path = t.TempDir()
	if err := InitializeGlobalWithConfig(cfg); err != nil {
		t.Fatalf("init reporter: %v", err)
	}
	t.Cleanup(func() { reporter = saved })
}

// barrier lets parallel tests start together so that their steps interleave.
// It gives up after a short wait: go test runs at most -parallel tests at once.
type barrier struct {
	wg  sync.WaitGroup
	all chan struct{}
}

func newBarrier(n int) *barrier {
	b := &barrier{all: make(chan struct{})}
	b.wg.Add(n)
	go func() { b.wg.Wait(); close(b.all) }()
	return b
}

func (b *barrier) arrive() {
	b.wg.Done()
	select {
	case <-b.all:
	case <-time.After(200 * time.Millisecond):
	}
}

func resultsByTitle(prefix string) map[string]*domain.TestResult {
	out := map[string]*domain.TestResult{}
	for _, r := range GetReporter().GetResults() {
		if strings.HasPrefix(r.Title, prefix) {
			out[r.Title] = r
		}
	}
	return out
}

func stepNames(steps []domain.TestStep) []string {
	var names []string
	for _, s := range steps {
		name := s.Data.Action
		if len(s.Steps) > 0 {
			name += "[" + strings.Join(stepNames(s.Steps), ",") + "]"
		}
		names = append(names, name)
	}
	return names
}

func message(r *domain.TestResult) string {
	if r.Message == nil {
		return ""
	}
	return *r.Message
}

func TestParallelTestsKeepTheirOwnSteps(t *testing.T) {
	useMemoryReporter(t)
	const n = 8

	started := newBarrier(n)
	t.Run("group", func(t *testing.T) {
		for i := 0; i < n; i++ {
			i := i
			t.Run(fmt.Sprintf("p%d", i), func(t *testing.T) {
				t.Parallel()
				Test(t, TestMetadata{Title: fmt.Sprintf("parallel %d", i)}, func() {
					started.arrive()
					Step(t, StepMetadata{Name: fmt.Sprintf("outer %d", i)}, func() {
						time.Sleep(time.Millisecond)
						Step(t, StepMetadata{Name: fmt.Sprintf("inner %d", i)}, func() {})
					})
					AddMessageT(t, fmt.Sprintf("message %d", i))
					AttachContentT(t, fmt.Sprintf("file %d", i), "data", "text/plain")
				})
			})
		}
	})

	results := resultsByTitle("parallel ")
	if len(results) != n {
		t.Fatalf("got %d results, want %d", len(results), n)
	}
	for i := 0; i < n; i++ {
		r := results[fmt.Sprintf("parallel %d", i)]
		wantSteps := fmt.Sprintf("outer %d[inner %d]", i, i)
		if got := strings.Join(stepNames(r.Steps), ","); got != wantSteps {
			t.Errorf("test %d steps = %q, want %q", i, got, wantSteps)
		}
		if got := message(r); got != fmt.Sprintf("message %d", i) {
			t.Errorf("test %d message = %q", i, got)
		}
		if len(r.Attachments) != 1 || r.Attachments[0].FileName != fmt.Sprintf("file %d", i) {
			t.Errorf("test %d attachments = %+v", i, r.Attachments)
		}
	}
}

func TestNestedSubtestReportsItsOwnResult(t *testing.T) {
	useMemoryReporter(t)

	Test(t, TestMetadata{Title: "nested parent"}, func() {
		Step(t, StepMetadata{Name: "parent before"}, func() {})
		t.Run("child", func(t *testing.T) {
			Test(t, TestMetadata{Title: "nested child"}, func() {
				Step(t, StepMetadata{Name: "child step"}, func() {})
				AddMessage("child message")
			})
		})
		Step(t, StepMetadata{Name: "parent after"}, func() {})
		AddMessage("parent message")
	})

	results := resultsByTitle("nested ")
	parent, child := results["nested parent"], results["nested child"]
	if parent == nil || child == nil {
		t.Fatalf("results = %v, want parent and child", results)
	}
	if got := strings.Join(stepNames(parent.Steps), ","); got != "parent before,parent after" {
		t.Errorf("parent steps = %q", got)
	}
	if got := strings.Join(stepNames(child.Steps), ","); got != "child step" {
		t.Errorf("child steps = %q", got)
	}
	if message(parent) != "parent message" || message(child) != "child message" {
		t.Errorf("messages: parent %q, child %q", message(parent), message(child))
	}
}

func TestStepInSubtestWithoutItsOwnTestJoinsTheParent(t *testing.T) {
	useMemoryReporter(t)

	Test(t, TestMetadata{Title: "joined parent"}, func() {
		Step(t, StepMetadata{Name: "outer"}, func() {
			t.Run("case", func(t *testing.T) {
				Step(t, StepMetadata{Name: "from subtest"}, func() {})
				AddMessageT(t, "from subtest")
			})
		})
	})

	r := resultsByTitle("joined ")["joined parent"]
	if r == nil {
		t.Fatal("no result")
	}
	if got := strings.Join(stepNames(r.Steps), ","); got != "outer[from subtest]" {
		t.Errorf("steps = %q", got)
	}
	if message(r) != "from subtest" {
		t.Errorf("message = %q", message(r))
	}
}

func TestUnscopedHelpersSkipAmbiguousParallelTests(t *testing.T) {
	if p := flag.Lookup("test.parallel"); p != nil && p.Value.String() == "1" {
		t.Skip("needs two tests running at once")
	}
	useMemoryReporter(t)

	started := newBarrier(2)
	t.Run("group", func(t *testing.T) {
		for i := 0; i < 2; i++ {
			i := i
			t.Run(fmt.Sprintf("p%d", i), func(t *testing.T) {
				t.Parallel()
				Test(t, TestMetadata{Title: fmt.Sprintf("ambiguous %d", i)}, func() {
					started.arrive()
					AddMessage("which test?")
					// Keep both tests running until both have tried.
					time.Sleep(10 * time.Millisecond)
				})
			})
		}
	})

	for title, r := range resultsByTitle("ambiguous ") {
		if message(r) != "" {
			t.Errorf("%s got message %q; a message without t must not land on a random parallel test", title, message(r))
		}
	}
}
