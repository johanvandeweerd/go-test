package test_test

import (
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/stretchr/testify/assert"

	"github.com/johanvandeweerd/go-test"
)

type closeRecorder struct {
	io.Reader
	closed bool
}

func (c *closeRecorder) Close() error {
	c.closed = true
	return nil
}

func TestReadAll(t *testing.T) {
	t.Run("should return everything that is read", func(t *testing.T) {
		reader := strings.NewReader("content")

		actual := test.ReadAll(t, reader)

		assert.Equal(t, "content", actual)
	})
	t.Run("should close the reader when it is a closer", func(t *testing.T) {
		reader := &closeRecorder{Reader: strings.NewReader("content")}

		test.ReadAll(t, reader)

		assert.True(t, reader.closed)
	})
	t.Run("should fail and stop the test when reading fails", func(t *testing.T) {
		reader := iotest.ErrReader(assert.AnError)

		fake := runWithFakeT(t, func(t testing.TB) { test.ReadAll(t, reader) })

		assert.True(t, fake.stopped)
		assert.Contains(t, fake.output, assert.AnError.Error())
	})
}
