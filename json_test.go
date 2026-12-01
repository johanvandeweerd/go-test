package test_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/johanvandeweerd/go-test"
)

func TestToJson(t *testing.T) {
	t.Run("should encode the value as JSON", func(t *testing.T) {
		value := struct {
			Name string `json:"name"`
			Age  int    `json:"age"`
		}{Name: "john", Age: 42}

		actual := test.ToJson(t, value)

		assert.Equal(t, `{"name":"john","age":42}`, actual)
	})
	t.Run("should fail and stop the test when the value can't be encoded as JSON", func(t *testing.T) {
		value := make(chan int)

		fake := runWithFakeT(t, func(t testing.TB) { test.ToJson(t, value) })

		assert.True(t, fake.stopped)
		assert.Contains(t, fake.output, "failed to encode chan int as JSON")
	})
}
