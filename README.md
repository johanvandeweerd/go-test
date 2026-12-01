# go-test

`go-test` is a collection of small helpers that make Go tests written with
[testify](https://github.com/stretchr/testify) shorter and easier to read. It
takes care of the setup and teardown of test cases, temporary files and
captured logs, and records HTTP requests and responses to assert on them, so a
test can focus on the behavior it tests.

## Installation

```shell
go get github.com/johanvandeweerd/go-test
```

The package is named `test`, the last element of the module path without the
`go-` prefix:

```go
import "github.com/johanvandeweerd/go-test"
```

## Example

Test cases get their setup and teardown from a wrapper, either built with
`NewTestcase` or `NewMockTestcase`:

```go
func TestRoleService(t *testing.T) {
	var vault *mock.MockVault
	var service *RoleService

	before := func(t *testing.T, controller *gomock.Controller) {
		vault = mock.NewMockVault(controller)
		service = NewRoleService(vault)
	}
	testcase := test.NewMockTestcase(before, test.NoopMock)

	t.Run("should list all roles", testcase(func(t *testing.T) {
		vault.EXPECT().ListRoles().Return([]string{"admin", "viewer"}, nil)

		roles, err := service.ListRoles()

		assert.NoError(t, err)
		assert.Equal(t, []string{"admin", "viewer"}, roles)
	}))
	t.Run("should return an error when Vault fails", testcase(func(t *testing.T) {
		vault.EXPECT().ListRoles().Return(nil, assert.AnError)

		_, err := service.ListRoles()

		assert.ErrorIs(t, err, assert.AnError)
	}))
}
```

or combined from smaller wrappers with `TestSetup`, which also accepts the
wrappers of `NewTestcase` and `NewMockTestcase`:

```go
func TestNotifier(t *testing.T) {
	var recorder *test.HttpRecorder
	var notifier *Notifier
	logs := new(bytes.Buffer)

	testcase := test.TestSetup(
		test.WithCaptureLogs(logs),
		test.NewTestcase(func(t *testing.T) {
			recorder = test.NewHttpRecorder(t)
			server := httptest.NewServer(recorder.Middleware(nil))
			t.Cleanup(server.Close)
			notifier = NewNotifier(server.Client(), server.URL+"/messages")
		}, test.Noop),
	)

	t.Run("should post the message", testcase(func(t *testing.T) {
		err := notifier.Notify("hello")

		assert.NoError(t, err)
		test.ContainsExchange(t, recorder.Exchanges(), test.Exchange{
			Request:  test.Request{Method: http.MethodPost, RequestURI: "/messages", Header: http.Header{"Content-Type": {"text/plain"}}, Body: "hello"},
			Response: test.Response{StatusCode: http.StatusOK},
		})
	}))
	t.Run("should log the message", testcase(func(t *testing.T) {
		notifier.Notify("hello")

		assert.Contains(t, logs.String(), `msg="sent message" text=hello`)
	}))
}
```

## Categories

Every category has its own file. Every function has a doc comment with an
example, which `go doc -all github.com/johanvandeweerd/go-test` shows.

| Category   | File          | Helpers for                                                                                   |
|------------|---------------|-----------------------------------------------------------------------------------------------|
| Test cases | `testcase.go` | Setup and teardown around test cases with `TestSetup` and its wrappers, or with `NewTestcase` |
| Mocks      | `mock.go`     | A new [gomock](https://github.com/uber-go/mock) controller for each test case                 |
| Files      | `file.go`     | Temporary files that are removed when the test finishes, and reading and writing files        |
| IO         | `io.go`       | Reading everything from a reader, like the body of an HTTP response                           |
| JSON       | `json.go`     | Encoding expected values as JSON                                                              |
| Gob        | `gob.go`      | Reading and writing gob encoded files                                                         |
| Numbers    | `number.go`   | Parsing numbers                                                                               |
| Logging    | `log.go`      | Debug logging and capturing the `log/slog` output of a test case                              |
| Waiting    | `wait.go`     | Waiting for something that happens in the background                                          |
| Network    | `net.go`      | A free port to start a server on                                                              |
| HTTP       | `http.go`     | Recording the requests and responses of a handler, and asserting on requests and responses    |
