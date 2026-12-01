package test

import (
	"testing"

	"go.uber.org/mock/gomock"
)

// NoopMock is a setup or teardown function for NewMockTestcase that does
// nothing.
//
// Example:
//
//	testcase := test.NewMockTestcase(before, test.NoopMock)
func NoopMock(*testing.T, *gomock.Controller) {}

// NewMockTestcase returns a wrapper like NewTestcase that also creates a new
// gomock controller for each test case and passes it to before and after. At
// the end of the test case the controller fails the test case when an expected
// call was not made. Use NoopMock when there is nothing to do.
//
// Example:
//
//	var vault *mock.MockVault
//	var service *RoleService
//
//	before := func(t *testing.T, controller *gomock.Controller) {
//		vault = mock.NewMockVault(controller)
//		service = NewRoleService(vault)
//	}
//	testcase := test.NewMockTestcase(before, test.NoopMock)
//
//	t.Run("should list all roles", testcase(func(t *testing.T) {
//		vault.EXPECT().ListRoles().Return([]string{"admin", "viewer"}, nil)
//
//		roles, err := service.ListRoles()
//
//		assert.NoError(t, err)
//		assert.Equal(t, []string{"admin", "viewer"}, roles)
//	}))
func NewMockTestcase(before func(t *testing.T, controller *gomock.Controller), after func(t *testing.T, controller *gomock.Controller)) Wrapper {
	return func(testFunc TestFunc) TestFunc {
		return func(t *testing.T) {
			controller := gomock.NewController(t)
			before(t, controller)
			defer after(t, controller)
			testFunc(t)
		}
	}
}

// WithMocks returns a wrapper that creates a new gomock controller for each
// test case and passes it to f, so f can create the mocks and the subject under
// test. At the end of the test case the controller fails the test case when an
// expected call was not made.
//
// Example:
//
//	var repository *mock.MockRepository
//	var service *UserService
//
//	testcase := test.TestSetup(
//		test.WithMocks(func(controller *gomock.Controller) {
//			repository = mock.NewMockRepository(controller)
//			service = NewUserService(repository)
//		}),
//	)
//
//	t.Run("should delete the user", testcase(func(t *testing.T) {
//		repository.EXPECT().Delete("john").Return(nil)
//
//		err := service.Delete("john")
//
//		assert.NoError(t, err)
//	}))
func WithMocks(f func(controller *gomock.Controller)) Wrapper {
	return func(testFunc TestFunc) TestFunc {
		return func(t *testing.T) {
			f(gomock.NewController(t))
			testFunc(t)
		}
	}
}
