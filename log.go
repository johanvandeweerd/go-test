package test

import (
	"bytes"
	"log"
	"log/slog"
	"os"
	"testing"
)

// LogLevelDebug replaces the default slog logger with a logger that writes all
// messages, including debug messages, as text to stdout. Call it from TestMain
// to see the debug logging of the code under test.
//
// Example:
//
//	func TestMain(m *testing.M) {
//		test.LogLevelDebug()
//		m.Run()
//	}
func LogLevelDebug() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})))
}

// WithCaptureLogs returns a wrapper that replaces the default slog logger with
// a logger that writes to buffer during each test case, so the test case can
// assert on what was logged. The buffer is reset before and the original
// logger is restored after each test case. Debug messages are not captured.
//
// Example:
//
//	logs := new(bytes.Buffer)
//	testcase := test.TestSetup(test.WithCaptureLogs(logs))
//
//	t.Run("should log that the input is invalid", testcase(func(t *testing.T) {
//		Process("invalid input")
//
//		assert.Contains(t, logs.String(), "invalid input")
//	}))
func WithCaptureLogs(buffer *bytes.Buffer) Wrapper {
	return func(testFunc TestFunc) TestFunc {
		return func(t *testing.T) {
			defaultLogger, logWriter, logFlags := slog.Default(), log.Writer(), log.Flags()
			defer func() {
				slog.SetDefault(defaultLogger)
				// slog.SetDefault redirects the log package to the new logger and
				// restoring the built-in default slog logger does not undo that.
				log.SetOutput(logWriter)
				log.SetFlags(logFlags)
			}()
			buffer.Reset()
			slog.SetDefault(slog.New(slog.NewTextHandler(buffer, nil)))
			testFunc(t)
		}
	}
}
