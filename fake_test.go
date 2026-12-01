package test_test

import (
	"fmt"
	"runtime"
	"testing"
)

// fakeT records the failures of a helper instead of failing the test.
type fakeT struct {
	testing.TB
	failed  bool
	stopped bool
	output  string
}

func (f *fakeT) Helper() {}

func (f *fakeT) Errorf(format string, args ...any) {
	f.failed = true
	f.output += fmt.Sprintf(format, args...)
}

func (f *fakeT) FailNow() {
	f.failed = true
	f.stopped = true
	runtime.Goexit()
}

// runWithFakeT calls f in a new goroutine, because FailNow of the fakeT stops
// the goroutine it is called from.
func runWithFakeT(t *testing.T, f func(t testing.TB)) *fakeT {
	fake := &fakeT{TB: t}
	done := make(chan struct{})
	go func() {
		defer close(done)
		f(fake)
	}()
	<-done
	return fake
}

func panics(f func()) (panicked bool) {
	defer func() { panicked = recover() != nil }()
	f()
	return false
}
