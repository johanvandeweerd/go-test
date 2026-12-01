package test

import (
	"crypto/rand"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// TempFile writes content to a new file in a temporary directory and returns
// the path to the file. The file is removed when the test finishes.
//
// Example:
//
//	path := test.TempFile(t, "name: test\n")
//
//	config, err := LoadConfig(path)
//
//	assert.NoError(t, err)
//	assert.Equal(t, "test", config.Name)
func TempFile[C ~string | ~[]byte](t testing.TB, content C) string {
	t.Helper()
	path := RandomFilename(t)
	WriteFile(t, path, content)
	return path
}

// RandomFilename returns the path to a file with a random name in a temporary
// directory, without creating the file. The directory is removed when the test
// finishes.
//
// Example:
//
//	path := test.RandomFilename(t)
//
//	err := SaveConfig(path, Config{Name: "test"})
//
//	assert.NoError(t, err)
//	assert.FileExists(t, path)
func RandomFilename(t testing.TB) string {
	t.Helper()
	return filepath.Join(t.TempDir(), rand.Text())
}

// ReadFile returns the content of the file at path.
//
// Example:
//
//	err := SaveConfig(path, Config{Name: "test"})
//
//	assert.NoError(t, err)
//	assert.Equal(t, "name: test\n", test.ReadFile(t, path))
func ReadFile(t testing.TB, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	require.NoError(t, err, "failed to read file %s", path)
	return string(content)
}

// WriteFile writes content to the file at path. Missing parent directories are
// created and an existing file is overwritten.
//
// Example:
//
//	test.WriteFile(t, filepath.Join(home, ".app", "config.yaml"), "name: test\n")
//
//	config, err := LoadConfig(home)
//
//	assert.NoError(t, err)
//	assert.Equal(t, "test", config.Name)
func WriteFile[C ~string | ~[]byte](t testing.TB, path string, content C) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), os.ModePerm), "failed to create the directory of file %s", path)
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644), "failed to write file %s", path)
}
