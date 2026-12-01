package test_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/johanvandeweerd/go-test"
)

type fakeRunnable struct {
	calls []string
}

func (r *fakeRunnable) Start() error {
	r.calls = append(r.calls, "start")
	return nil
}

func (r *fakeRunnable) Stop() error {
	r.calls = append(r.calls, "stop")
	return nil
}

func TestTestSetup(t *testing.T) {
	t.Run("should run the setup in the given order and the teardown in reverse order", func(t *testing.T) {
		var calls []string
		record := func(call string) func() { return func() { calls = append(calls, call) } }
		testcase := test.TestSetup(
			test.Around(record("before 1"), record("after 1")),
			test.Around(record("before 2"), record("after 2")),
		)

		testcase(func(*testing.T) { calls = append(calls, "test") })(t)

		assert.Equal(t, []string{"before 1", "before 2", "test", "after 2", "after 1"}, calls)
	})
	t.Run("should only run the test case when there are no wrappers", func(t *testing.T) {
		var called bool
		testcase := test.TestSetup()

		testcase(func(*testing.T) { called = true })(t)

		assert.True(t, called)
	})
}

func TestBefore(t *testing.T) {
	t.Run("should call the function before the test case", func(t *testing.T) {
		var calls []string
		testcase := test.TestSetup(test.Before(func() { calls = append(calls, "before") }))

		testcase(func(*testing.T) { calls = append(calls, "test") })(t)

		assert.Equal(t, []string{"before", "test"}, calls)
	})
}

func TestAfter(t *testing.T) {
	t.Run("should call the function after the test case", func(t *testing.T) {
		var calls []string
		testcase := test.TestSetup(test.After(func() { calls = append(calls, "after") }))

		testcase(func(*testing.T) { calls = append(calls, "test") })(t)

		assert.Equal(t, []string{"test", "after"}, calls)
	})
	t.Run("should call the function when the test case panics", func(t *testing.T) {
		var called bool
		testcase := test.TestSetup(test.After(func() { called = true }))

		panicked := panics(func() { testcase(func(*testing.T) { panic("test case panics") })(t) })

		assert.True(t, panicked)
		assert.True(t, called)
	})
}

func TestAround(t *testing.T) {
	t.Run("should call before at the start and after at the end of the test case", func(t *testing.T) {
		var calls []string
		testcase := test.TestSetup(test.Around(func() { calls = append(calls, "before") }, func() { calls = append(calls, "after") }))

		testcase(func(*testing.T) { calls = append(calls, "test") })(t)

		assert.Equal(t, []string{"before", "test", "after"}, calls)
	})
	t.Run("should call after when the test case panics", func(t *testing.T) {
		var called bool
		testcase := test.TestSetup(test.Around(func() {}, func() { called = true }))

		panicked := panics(func() { testcase(func(*testing.T) { panic("test case panics") })(t) })

		assert.True(t, panicked)
		assert.True(t, called)
	})
}

func TestWithRunnable(t *testing.T) {
	t.Run("should start the runnable before and stop it after the test case", func(t *testing.T) {
		runnable := &fakeRunnable{}
		testcase := test.TestSetup(test.WithRunnable(runnable))

		testcase(func(*testing.T) { runnable.calls = append(runnable.calls, "test") })(t)

		assert.Equal(t, []string{"start", "test", "stop"}, runnable.calls)
	})
}

func TestWithRunnableFunc(t *testing.T) {
	t.Run("should start and stop a new runnable for each test case", func(t *testing.T) {
		var runnables []*fakeRunnable
		testcase := test.TestSetup(test.WithRunnableFunc(func() *fakeRunnable {
			runnable := &fakeRunnable{}
			runnables = append(runnables, runnable)
			return runnable
		}))

		testcase(test.Noop)(t)
		testcase(test.Noop)(t)

		assert.Equal(t, []*fakeRunnable{{calls: []string{"start", "stop"}}, {calls: []string{"start", "stop"}}}, runnables)
	})
}

func TestNewTestcase(t *testing.T) {
	t.Run("should call before at the start and after at the end of the test case", func(t *testing.T) {
		var calls []string
		record := func(call string) func(*testing.T) { return func(*testing.T) { calls = append(calls, call) } }
		testcase := test.NewTestcase(record("before"), record("after"))

		testcase(record("test"))(t)

		assert.Equal(t, []string{"before", "test", "after"}, calls)
	})
	t.Run("should pass the t of the test case to before and after", func(t *testing.T) {
		var received []*testing.T
		record := func(t *testing.T) { received = append(received, t) }
		testcase := test.NewTestcase(record, record)

		testcase(test.Noop)(t)

		assert.Equal(t, []*testing.T{t, t}, received)
	})
	t.Run("should call after when the test case panics", func(t *testing.T) {
		var called bool
		testcase := test.NewTestcase(test.Noop, func(*testing.T) { called = true })

		panicked := panics(func() { testcase(func(*testing.T) { panic("test case panics") })(t) })

		assert.True(t, panicked)
		assert.True(t, called)
	})
}
