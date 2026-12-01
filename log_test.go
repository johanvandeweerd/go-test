package test_test

import (
	"bytes"
	"io"
	"log"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/johanvandeweerd/go-test"
)

func TestLogLevelDebug(t *testing.T) {
	var defaultLogger *slog.Logger
	var logWriter io.Writer
	var logFlags int

	before := func(*testing.T) {
		defaultLogger, logWriter, logFlags = slog.Default(), log.Writer(), log.Flags()
	}
	after := func(*testing.T) {
		slog.SetDefault(defaultLogger)
		log.SetOutput(logWriter)
		log.SetFlags(logFlags)
	}
	testcase := test.NewTestcase(before, after)

	t.Run("should make the default logger log debug messages", testcase(func(t *testing.T) {
		test.LogLevelDebug()

		assert.True(t, slog.Default().Enabled(t.Context(), slog.LevelDebug))
	}))
}

func TestWithCaptureLogs(t *testing.T) {
	t.Run("should capture the logs of the test case", func(t *testing.T) {
		logs := new(bytes.Buffer)
		testcase := test.TestSetup(test.WithCaptureLogs(logs))

		testcase(func(*testing.T) { slog.Info("hello") })(t)

		assert.Contains(t, logs.String(), "level=INFO msg=hello")
	})
	t.Run("should not capture debug messages", func(t *testing.T) {
		logs := new(bytes.Buffer)
		testcase := test.TestSetup(test.WithCaptureLogs(logs))

		testcase(func(*testing.T) { slog.Debug("hello") })(t)

		assert.Empty(t, logs.String())
	})
	t.Run("should reset the buffer before the test case", func(t *testing.T) {
		logs := bytes.NewBufferString("previous logs")
		testcase := test.TestSetup(test.WithCaptureLogs(logs))

		testcase(test.Noop)(t)

		assert.Empty(t, logs.String())
	})
	t.Run("should restore the default logger after the test case", func(t *testing.T) {
		logs := new(bytes.Buffer)
		defaultLogger := slog.Default()
		testcase := test.TestSetup(test.WithCaptureLogs(logs))

		testcase(test.Noop)(t)

		assert.Same(t, defaultLogger, slog.Default())
	})
	t.Run("should restore the output of the log package after the test case", func(t *testing.T) {
		logs := new(bytes.Buffer)
		logWriter, logFlags := log.Writer(), log.Flags()
		testcase := test.TestSetup(test.WithCaptureLogs(logs))

		testcase(test.Noop)(t)

		assert.Equal(t, logWriter, log.Writer())
		assert.Equal(t, logFlags, log.Flags())
	})
}
