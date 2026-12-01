package test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// ToJson returns v encoded as JSON.
//
// Example:
//
//	err := PrintCredentials(stdout, credentials)
//
//	assert.NoError(t, err)
//	assert.Equal(t, test.ToJson(t, credentials)+"\n", stdout.String())
func ToJson(t testing.TB, v any) string {
	t.Helper()
	content, err := json.Marshal(v)
	require.NoError(t, err, "failed to encode %T as JSON", v)
	return string(content)
}
