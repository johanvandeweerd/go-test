package test_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/johanvandeweerd/go-test"
)

func TestReadGobFile(t *testing.T) {
	t.Run("should decode the gob encoded file", func(t *testing.T) {
		path := test.RandomFilename(t)
		test.WriteGobFile(t, path, map[string]int{"one": 1})

		actual := test.ReadGobFile[map[string]int](t, path)

		assert.Equal(t, map[string]int{"one": 1}, actual)
	})
	t.Run("should fail and stop the test when the file is not gob encoded", func(t *testing.T) {
		path := test.TempFile(t, "not gob encoded")

		fake := runWithFakeT(t, func(t testing.TB) { test.ReadGobFile[string](t, path) })

		assert.True(t, fake.stopped)
		assert.Contains(t, fake.output, "failed to gob decode file "+path)
	})
	t.Run("should fail and stop the test when the file does not exist", func(t *testing.T) {
		path := test.RandomFilename(t)

		fake := runWithFakeT(t, func(t testing.TB) { test.ReadGobFile[string](t, path) })

		assert.True(t, fake.stopped)
		assert.Contains(t, fake.output, "failed to read file "+path)
	})
}

func TestWriteGobFile(t *testing.T) {
	t.Run("should write the value gob encoded to the file", func(t *testing.T) {
		path := test.RandomFilename(t)

		test.WriteGobFile(t, path, "value")

		assert.Equal(t, "value", test.ReadGobFile[string](t, path))
	})
	t.Run("should create the missing parent directories", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "parent", "child", "file")

		test.WriteGobFile(t, path, "value")

		assert.Equal(t, "value", test.ReadGobFile[string](t, path))
	})
	t.Run("should fail and stop the test when the value can't be gob encoded", func(t *testing.T) {
		path := test.RandomFilename(t)

		fake := runWithFakeT(t, func(t testing.TB) { test.WriteGobFile(t, path, func() {}) })

		assert.True(t, fake.stopped)
		assert.Contains(t, fake.output, "failed to gob encode func()")
		assert.NoFileExists(t, path)
	})
}
