package test_test

import (
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/johanvandeweerd/go-test"
)

func TestWaitFor(t *testing.T) {
	testcase := test.TestSetup(func(testFunc test.TestFunc) test.TestFunc {
		return func(t *testing.T) { synctest.Test(t, testFunc) }
	})

	t.Run("should return true when the condition becomes true before the timeout", testcase(func(t *testing.T) {
		var ready atomic.Bool
		time.AfterFunc(100*time.Millisecond, func() { ready.Store(true) })
		start := time.Now()

		actual := test.WaitFor(ready.Load)

		assert.True(t, actual)
		assert.Less(t, time.Since(start), 250*time.Millisecond)
	}))
	t.Run("should return true without waiting when the condition is true", testcase(func(t *testing.T) {
		start := time.Now()

		actual := test.WaitFor(func() bool { return true })

		assert.True(t, actual)
		assert.Zero(t, time.Since(start))
	}))
	t.Run("should return false after 250 milliseconds when the condition stays false", testcase(func(t *testing.T) {
		start := time.Now()

		actual := test.WaitFor(func() bool { return false })

		assert.False(t, actual)
		assert.Equal(t, 250*time.Millisecond, time.Since(start))
	}))
	t.Run("should return false after the given timeout when the condition stays false", testcase(func(t *testing.T) {
		start := time.Now()

		actual := test.WaitFor(func() bool { return false }, time.Second)

		assert.False(t, actual)
		assert.Equal(t, time.Second, time.Since(start))
	}))
}
