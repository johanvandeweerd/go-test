package test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestFunc is the function of a single test case, as passed to t.Run. A
// Wrapper turns a TestFunc into a TestFunc that also runs setup and teardown.
//
// Example:
//
//	var testFunc test.TestFunc = testcase(func(t *testing.T) {
//		assert.True(t, repository.IsEmpty())
//	})
//
//	t.Run("should be empty", testFunc)
type TestFunc func(t *testing.T)

// Wrapper wraps the function of a test case with setup and teardown code.
// Combine wrappers with TestSetup.
//
// Example:
//
//	withTempHome := test.Wrapper(func(testFunc test.TestFunc) test.TestFunc {
//		return func(t *testing.T) {
//			t.Setenv("HOME", t.TempDir())
//			testFunc(t)
//		}
//	})
//
//	testcase := test.TestSetup(withTempHome)
type Wrapper func(testFunc TestFunc) TestFunc

// Runnable is something that runs in the background during a test case, like
// a server or a worker.
//
// Example:
//
//	var runnable test.Runnable = NewWorker()
//
//	testcase := test.TestSetup(test.WithRunnable(runnable))
type Runnable interface {
	Start() error
	Stop() error
}

// TestSetup combines wrappers into a single wrapper that is applied to each
// test case. The setup of the wrappers runs in the given order before the test
// case and their teardown runs in reverse order after it.
//
// Example:
//
//	var repository *Repository
//
//	testcase := test.TestSetup(
//		test.Before(func() { repository = NewRepository() }),
//		test.After(func() { repository.Close() }),
//	)
//
//	t.Run("should save a user", testcase(func(t *testing.T) {
//		err := repository.Save(User{Name: "john"})
//
//		assert.NoError(t, err)
//	}))
func TestSetup(wrappers ...Wrapper) Wrapper {
	return func(testFunc TestFunc) TestFunc {
		for _, wrapper := range slices.Backward(wrappers) {
			testFunc = wrapper(testFunc)
		}
		return testFunc
	}
}

// Before returns a wrapper that calls f before each test case.
//
// Example:
//
//	var stdout *bytes.Buffer
//
//	testcase := test.TestSetup(
//		test.Before(func() { stdout = new(bytes.Buffer) }),
//	)
func Before(f func()) Wrapper {
	return func(testFunc TestFunc) TestFunc {
		return func(t *testing.T) {
			f()
			testFunc(t)
		}
	}
}

// After returns a wrapper that calls f after each test case, also when the
// test case fails or panics.
//
// Example:
//
//	testcase := test.TestSetup(
//		test.After(func() { _ = os.Remove(cacheFile) }),
//	)
func After(f func()) Wrapper {
	return func(testFunc TestFunc) TestFunc {
		return func(t *testing.T) {
			defer f()
			testFunc(t)
		}
	}
}

// Around returns a wrapper that calls before at the start and after at the end
// of each test case, also when the test case fails or panics. It fits pairs of
// functions that change and restore global state.
//
// Example:
//
//	testcase := test.TestSetup(
//		test.Around(clock.Freeze, clock.Unfreeze),
//	)
func Around(before func(), after func()) Wrapper {
	return func(testFunc TestFunc) TestFunc {
		return func(t *testing.T) {
			before()
			defer after()
			testFunc(t)
		}
	}
}

// WithRunnable returns a wrapper that starts r before and stops it after each
// test case. The test case fails when starting or stopping returns an error.
//
// Example:
//
//	eventBus := NewEventBus()
//
//	testcase := test.TestSetup(test.WithRunnable(eventBus))
func WithRunnable(r Runnable) Wrapper {
	return func(testFunc TestFunc) TestFunc {
		return func(t *testing.T) {
			require.NoError(t, r.Start())
			defer func() { require.NoError(t, r.Stop()) }()
			testFunc(t)
		}
	}
}

// WithRunnableFunc returns a wrapper like WithRunnable that calls f to create
// a new runnable for each test case.
//
// Example:
//
//	var worker *Worker
//
//	testcase := test.TestSetup(
//		test.WithRunnableFunc(func() *Worker {
//			worker = NewWorker()
//			return worker
//		}),
//	)
func WithRunnableFunc[R Runnable](f func() R) Wrapper {
	return func(testFunc TestFunc) TestFunc {
		return func(t *testing.T) {
			WithRunnable(f())(testFunc)(t)
		}
	}
}

// Noop is a setup or teardown function for NewTestcase that does nothing.
//
// Example:
//
//	testcase := test.NewTestcase(before, test.Noop)
func Noop(*testing.T) {}

// NewTestcase returns a wrapper that calls before at the start and after at
// the end of each test case. Unlike Before, After and Around, both functions
// get the *testing.T of the test case. Use Noop when there is nothing to do.
//
// Example:
//
//	var stdout *bytes.Buffer
//
//	before := func(t *testing.T) {
//		stdout = new(bytes.Buffer)
//	}
//	testcase := test.NewTestcase(before, test.Noop)
//
//	t.Run("should print the version", testcase(func(t *testing.T) {
//		PrintVersion(stdout)
//
//		assert.Equal(t, "1.0.0\n", stdout.String())
//	}))
func NewTestcase(before func(t *testing.T), after func(t *testing.T)) Wrapper {
	return func(testFunc TestFunc) TestFunc {
		return func(t *testing.T) {
			before(t)
			defer after(t)
			testFunc(t)
		}
	}
}
