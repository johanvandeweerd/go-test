package test_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/johanvandeweerd/go-test"
)

func TestTempFile(t *testing.T) {
	t.Run("should write a string to a temporary file", func(t *testing.T) {
		path := test.TempFile(t, "content")

		assert.Equal(t, "content", test.ReadFile(t, path))
	})
	t.Run("should write bytes to a temporary file", func(t *testing.T) {
		path := test.TempFile(t, []byte{0x01, 0x02})

		assert.Equal(t, "\x01\x02", test.ReadFile(t, path))
	})
	t.Run("should write to a new file for each call", func(t *testing.T) {
		first := test.TempFile(t, "first")
		second := test.TempFile(t, "second")

		assert.NotEqual(t, first, second)
	})
	t.Run("should remove the file when the test finishes", func(t *testing.T) {
		var path string

		t.Run("test", func(t *testing.T) { path = test.TempFile(t, "content") })

		assert.NoFileExists(t, path)
	})
}

func TestRandomFilename(t *testing.T) {
	t.Run("should return the path to a file that does not exist in a directory that exists", func(t *testing.T) {
		path := test.RandomFilename(t)

		assert.NoFileExists(t, path)
		assert.DirExists(t, filepath.Dir(path))
	})
	t.Run("should return a different path for each call", func(t *testing.T) {
		first := test.RandomFilename(t)
		second := test.RandomFilename(t)

		assert.NotEqual(t, first, second)
	})
}

func TestReadFile(t *testing.T) {
	t.Run("should return the content of the file", func(t *testing.T) {
		path := test.TempFile(t, "content")

		actual := test.ReadFile(t, path)

		assert.Equal(t, "content", actual)
	})
	t.Run("should fail and stop the test when the file does not exist", func(t *testing.T) {
		path := test.RandomFilename(t)

		fake := runWithFakeT(t, func(t testing.TB) { test.ReadFile(t, path) })

		assert.True(t, fake.stopped)
		assert.Contains(t, fake.output, "failed to read file "+path)
	})
}

func TestWriteFile(t *testing.T) {
	t.Run("should write the content to the file", func(t *testing.T) {
		path := test.RandomFilename(t)

		test.WriteFile(t, path, "content")

		assert.Equal(t, "content", test.ReadFile(t, path))
	})
	t.Run("should create the missing parent directories", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "parent", "child", "file")

		test.WriteFile(t, path, "content")

		assert.Equal(t, "content", test.ReadFile(t, path))
	})
	t.Run("should overwrite an existing file", func(t *testing.T) {
		path := test.TempFile(t, "old content")

		test.WriteFile(t, path, "new")

		assert.Equal(t, "new", test.ReadFile(t, path))
	})
	t.Run("should fail and stop the test when the file can't be written", func(t *testing.T) {
		path := filepath.Join(test.TempFile(t, "a file instead of a directory"), "file")

		fake := runWithFakeT(t, func(t testing.TB) { test.WriteFile(t, path, "content") })

		assert.True(t, fake.stopped)
		assert.Contains(t, fake.output, "failed to create the directory of file "+path)
	})
}
