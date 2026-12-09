package qase

import (
	"strings"
	"sync"
	"testing"

	"github.com/qase-tms/qase-go/pkg/qase-go/domain"
	"github.com/qase-tms/qase-go/pkg/qase-go/logging"
)

// testScope holds what is being reported for one running test.
//
// Scopes are keyed by t.Name() rather than by *testing.T: a subtest has no
// pointer to its parent, but its name extends the parent's with "/", so a
// step in a t.Run subtest can still find the test it belongs to. Names are
// unique within a test binary.
type testScope struct {
	results []*domain.TestResult
	steps   []*domain.TestStep
}

var (
	scopesMu sync.Mutex
	scopes   = map[string]*testScope{}

	ambiguousWarning sync.Once
)

func scopeLocked(name string) *testScope {
	s := scopes[name]
	if s == nil {
		s = &testScope{}
		scopes[name] = s
	}
	return s
}

func dropIfEmptyLocked(name string) {
	if s := scopes[name]; s != nil && len(s.results) == 0 && len(s.steps) == 0 {
		delete(scopes, name)
	}
}

func parentName(name string) (string, bool) {
	i := strings.LastIndex(name, "/")
	if i < 0 {
		return "", false
	}
	return name[:i], true
}

func beginResult(t *testing.T, result *domain.TestResult) {
	scopesMu.Lock()
	defer scopesMu.Unlock()
	s := scopeLocked(t.Name())
	s.results = append(s.results, result)
}

// endResult stops routing anything to result. It runs before the result is
// handed to the reporter so that nothing writes to it afterwards.
func endResult(t *testing.T, result *domain.TestResult) {
	scopesMu.Lock()
	defer scopesMu.Unlock()
	name := t.Name()
	s := scopes[name]
	if s == nil {
		return
	}
	for i := len(s.results) - 1; i >= 0; i-- {
		if s.results[i] == result {
			s.results = append(s.results[:i], s.results[i+1:]...)
			break
		}
	}
	if len(s.results) == 0 {
		s.steps = nil
	}
	dropIfEmptyLocked(name)
}

// lookupLocked finds the result t reports into and the innermost open step,
// walking up from t to the test that called qase.Test.
func lookupLocked(t *testing.T) (*domain.TestResult, *domain.TestStep) {
	var parent *domain.TestStep
	for name, ok := t.Name(), true; ok; name, ok = parentName(name) {
		s := scopes[name]
		if s == nil {
			continue
		}
		if parent == nil && len(s.steps) > 0 {
			parent = s.steps[len(s.steps)-1]
		}
		if len(s.results) > 0 {
			return s.results[len(s.results)-1], parent
		}
	}
	return nil, nil
}

func currentResult(t *testing.T) *domain.TestResult {
	scopesMu.Lock()
	defer scopesMu.Unlock()
	result, _ := lookupLocked(t)
	return result
}

// soleResult is the result helpers without a t report into: the innermost
// running test, as long as all running tests are nested in one another.
// With parallel tests it cannot tell which one is calling, so it returns nil.
func soleResult() *domain.TestResult {
	scopesMu.Lock()
	defer scopesMu.Unlock()
	var deepest string
	found := false
	for name, s := range scopes {
		if len(s.results) == 0 {
			continue
		}
		switch {
		case !found || strings.HasPrefix(name, deepest+"/"):
			deepest, found = name, true
		case strings.HasPrefix(deepest, name+"/"):
		default:
			ambiguousWarning.Do(func() {
				logging.Warn("Several Qase tests run in parallel: AddMessage, AddAttachments and AttachContent " +
					"cannot tell which test they belong to and are ignored. Use AddMessageT, AddAttachmentsT " +
					"and AttachContentT, which take the test's *testing.T.")
			})
			return nil
		}
	}
	if !found {
		return nil
	}
	s := scopes[deepest]
	return s.results[len(s.results)-1]
}

// pushStep opens step in t and returns the result it reports into, or nil
// when t is not inside a qase.Test.
func pushStep(t *testing.T, step *domain.TestStep) *domain.TestResult {
	scopesMu.Lock()
	defer scopesMu.Unlock()
	result, _ := lookupLocked(t)
	if result == nil {
		return nil
	}
	s := scopeLocked(t.Name())
	s.steps = append(s.steps, step)
	return result
}

// popStep closes step and attaches it to the enclosing step, or to result
// when there is none.
func popStep(t *testing.T, step *domain.TestStep, result *domain.TestResult) {
	scopesMu.Lock()
	defer scopesMu.Unlock()
	name := t.Name()
	if s := scopes[name]; s != nil && len(s.steps) > 0 {
		if top := s.steps[len(s.steps)-1]; top != step {
			logging.Warn("Step stack mismatch: expected %p, got %p", step, top)
		}
		s.steps = s.steps[:len(s.steps)-1]
	}
	dropIfEmptyLocked(name)

	owner, parent := lookupLocked(t)
	switch {
	case owner != result:
		// The test ended while the step ran, e.g. in a goroutine that outlived it.
		logging.Warn("Step %q finished after its test and is not reported", step.Data.Action)
	case parent != nil:
		parent.AddStep(*step)
	default:
		result.AddStep(*step)
	}
}

// withResult runs fn on result under the scope lock, so that writes from a
// test and from its subtests or goroutines do not race.
func withResult(result *domain.TestResult, fn func(*domain.TestResult)) {
	if result == nil {
		return
	}
	scopesMu.Lock()
	defer scopesMu.Unlock()
	fn(result)
}

func resetScopes() {
	scopesMu.Lock()
	defer scopesMu.Unlock()
	scopes = map[string]*testScope{}
}
