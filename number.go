package test

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

// ParseInt parses s as a base 10 integer.
//
// Example:
//
//	backup := Backup(path)
//
//	timestamp := test.ParseInt(t, backup[len(backup)-14:])
//	assert.GreaterOrEqual(t, timestamp, start)
func ParseInt(t testing.TB, s string) int64 {
	t.Helper()
	result, err := strconv.ParseInt(s, 10, 64)
	require.NoError(t, err, "failed to parse %q as an integer", s)
	return result
}
