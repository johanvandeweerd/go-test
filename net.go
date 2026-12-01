package test

import (
	"net"
	"testing"

	"github.com/stretchr/testify/require"
)

// FreePort returns a TCP port on localhost that is free at the moment of the
// call, to start a server on in a test.
//
// Example:
//
//	port := test.FreePort(t)
//	server := NewServer(fmt.Sprintf("localhost:%d", port))
func FreePort(t testing.TB) int {
	t.Helper()
	listener, err := net.Listen("tcp", "localhost:0")
	require.NoError(t, err, "failed to find a free port")
	defer listener.Close()
	return listener.Addr().(*net.TCPAddr).Port
}
