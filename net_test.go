package test_test

import (
	"fmt"
	"net"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/johanvandeweerd/go-test"
)

func canListen(port int) bool {
	listener, err := net.Listen("tcp", fmt.Sprintf("localhost:%d", port))
	if err != nil {
		return false
	}
	return listener.Close() == nil
}

func TestFreePort(t *testing.T) {
	t.Run("should return a port that is free", func(t *testing.T) {
		actual := test.FreePort(t)

		assert.True(t, canListen(actual))
	})
}
