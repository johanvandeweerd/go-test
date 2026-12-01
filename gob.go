package test

import (
	"bytes"
	"encoding/gob"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// ReadGobFile decodes the gob encoded file at path into a value of type T.
//
// Example:
//
//	_, err := cache.Get("key", func() (string, error) { return "value", nil })
//
//	assert.NoError(t, err)
//	assert.Equal(t, "value", test.ReadGobFile[string](t, cacheFile))
func ReadGobFile[T any](t testing.TB, path string) T {
	t.Helper()
	var result T
	err := gob.NewDecoder(strings.NewReader(ReadFile(t, path))).Decode(&result)
	require.NoError(t, err, "failed to gob decode file %s", path)
	return result
}

// WriteGobFile gob encodes v and writes it to the file at path. Missing parent
// directories are created and an existing file is overwritten.
//
// Example:
//
//	test.WriteGobFile(t, cacheFile, "cached value")
//
//	actual, err := cache.Get("key", load)
//
//	assert.NoError(t, err)
//	assert.Equal(t, "cached value", actual)
func WriteGobFile(t testing.TB, path string, v any) {
	t.Helper()
	var buffer bytes.Buffer
	require.NoError(t, gob.NewEncoder(&buffer).Encode(v), "failed to gob encode %T", v)
	WriteFile(t, path, buffer.Bytes())
}
