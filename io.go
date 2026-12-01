package test

import (
	"io"
	"testing"

	"github.com/stretchr/testify/require"
)

// ReadAll reads from r until EOF and returns what was read. When r is also an
// io.Closer, like the body of an HTTP response, it is closed afterwards.
//
// Example:
//
//	response, err := http.Get(server.URL + "/version")
//
//	assert.NoError(t, err)
//	assert.Equal(t, "1.0.0", test.ReadAll(t, response.Body))
func ReadAll(t testing.TB, r io.Reader) string {
	t.Helper()
	if closer, ok := r.(io.Closer); ok {
		defer closer.Close()
	}
	content, err := io.ReadAll(r)
	require.NoError(t, err, "failed to read all data")
	return string(content)
}
