package test_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/johanvandeweerd/go-test"
)

func TestNewMockTestcase(t *testing.T) {
	t.Run("should pass the same controller to before and after", func(t *testing.T) {
		var controllers []*gomock.Controller
		record := func(_ *testing.T, controller *gomock.Controller) { controllers = append(controllers, controller) }
		testcase := test.NewMockTestcase(record, record)

		testcase(test.Noop)(t)

		assert.Len(t, controllers, 2)
		assert.Same(t, controllers[0], controllers[1])
	})
	t.Run("should create the controller with the t of the test case", func(t *testing.T) {
		var controller *gomock.Controller
		before := func(_ *testing.T, c *gomock.Controller) { controller = c }
		testcase := test.NewMockTestcase(before, test.NoopMock)

		testcase(test.Noop)(t)

		assert.Equal(t, t, controller.T)
	})
	t.Run("should create a new controller for each test case", func(t *testing.T) {
		var controllers []*gomock.Controller
		before := func(_ *testing.T, controller *gomock.Controller) { controllers = append(controllers, controller) }
		testcase := test.NewMockTestcase(before, test.NoopMock)

		testcase(test.Noop)(t)
		testcase(test.Noop)(t)

		assert.Len(t, controllers, 2)
		assert.NotSame(t, controllers[0], controllers[1])
	})
	t.Run("should call after when the test case panics", func(t *testing.T) {
		var called bool
		testcase := test.NewMockTestcase(test.NoopMock, func(*testing.T, *gomock.Controller) { called = true })

		panicked := panics(func() { testcase(func(*testing.T) { panic("test case panics") })(t) })

		assert.True(t, panicked)
		assert.True(t, called)
	})
}

func TestWithMocks(t *testing.T) {
	t.Run("should pass a controller to the function before the test case", func(t *testing.T) {
		var calls []string
		testcase := test.TestSetup(test.WithMocks(func(*gomock.Controller) { calls = append(calls, "mocks") }))

		testcase(func(*testing.T) { calls = append(calls, "test") })(t)

		assert.Equal(t, []string{"mocks", "test"}, calls)
	})
	t.Run("should create the controller with the t of the test case", func(t *testing.T) {
		var controller *gomock.Controller
		testcase := test.TestSetup(test.WithMocks(func(c *gomock.Controller) { controller = c }))

		testcase(test.Noop)(t)

		assert.Equal(t, t, controller.T)
	})
}
