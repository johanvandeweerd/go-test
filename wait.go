package test

import "time"

// WaitFor calls condition until it returns true or the timeout expires and
// returns whether condition returned true. The timeout is optional and defaults
// to 250 milliseconds. Use it to wait for something that happens in the
// background before asserting on it.
//
// Example:
//
//	worker.Submit(job)
//
//	assert.True(t, test.WaitFor(func() bool { return worker.Processed() == 1 }, time.Second))
func WaitFor(condition func() bool, timeout ...time.Duration) bool {
	deadline := time.Now().Add(250 * time.Millisecond)
	if len(timeout) > 0 {
		deadline = time.Now().Add(timeout[0])
	}
	for time.Now().Before(deadline) {
		if condition() {
			return true
		}
		time.Sleep(10 * time.Millisecond)
	}
	return condition()
}
