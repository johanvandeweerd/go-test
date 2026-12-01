package test_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/johanvandeweerd/go-test"
)

func TestParseInt(t *testing.T) {
	t.Run("should parse the string as an integer", func(t *testing.T) {
		actual := test.ParseInt(t, "-42")

		assert.Equal(t, int64(-42), actual)
	})
	t.Run("should fail and stop the test when the string is not an integer", func(t *testing.T) {
		fake := runWithFakeT(t, func(t testing.TB) { test.ParseInt(t, "abc") })

		assert.True(t, fake.stopped)
		assert.Contains(t, fake.output, `failed to parse "abc" as an integer`)
	})
}
