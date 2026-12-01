package test_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/johanvandeweerd/go-test"
)

func TestContainsExchange(t *testing.T) {
	exchanges := []test.Exchange{
		{
			Request:  test.Request{Method: http.MethodGet, RequestURI: "/health", Header: http.Header{"User-Agent": {"Go-http-client/1.1"}}},
			Response: test.Response{StatusCode: http.StatusOK},
		},
		exchange(
			http.Header{"Content-Type": {"text/plain"}, "User-Agent": {"Go-http-client/1.1"}},
			http.Header{"Content-Type": {"application/json"}, "Location": {"/messages/1"}},
		),
	}

	t.Run("should pass when the exchanges contain the exchange", func(t *testing.T) {
		expected := exchange(
			http.Header{"Content-Type": {"text/plain"}, "User-Agent": {"Go-http-client/1.1"}},
			http.Header{"Content-Type": {"application/json"}, "Location": {"/messages/1"}},
		)

		actual := test.ContainsExchange(t, exchanges, expected)

		assert.True(t, actual)
	})
	t.Run("should pass when the exchange has only some of the headers", func(t *testing.T) {
		expected := exchange(http.Header{"Content-Type": {"text/plain"}}, http.Header{"Location": {"/messages/1"}})

		actual := test.ContainsExchange(t, exchanges, expected)

		assert.True(t, actual)
	})
	t.Run("should pass when the exchange has no headers", func(t *testing.T) {
		expected := exchange(nil, nil)

		actual := test.ContainsExchange(t, exchanges, expected)

		assert.True(t, actual)
	})
	t.Run("should treat an empty header like no header", func(t *testing.T) {
		expected := exchange(http.Header{}, http.Header{})

		actual := test.ContainsExchange(t, exchanges, expected)

		assert.True(t, actual)
	})
	t.Run("should compare the header names case-insensitively", func(t *testing.T) {
		expected := exchange(http.Header{"content-type": {"text/plain"}}, http.Header{"LOCATION": {"/messages/1"}})

		actual := test.ContainsExchange(t, exchanges, expected)

		assert.True(t, actual)
	})
	t.Run("should fail and show the exchanges when the exchanges don't contain the exchange", func(t *testing.T) {
		expected := exchange(nil, nil)
		expected.Request.Body = "goodbye"
		var actual bool

		fake := runWithFakeT(t, func(t testing.TB) { actual = test.ContainsExchange(t, exchanges, expected) })

		assert.False(t, actual)
		assert.True(t, fake.failed)
		assert.Contains(t, fake.output, `Exchange not found: test.Exchange{Request:test.Request{Method:"POST", RequestURI:"/messages", Header:http.Header(nil), Body:"goodbye"}`)
		assert.Contains(t, fake.output, `RequestURI:"/health"`)
		assert.Contains(t, fake.output, `Body:"hello"`)
	})
	t.Run("should fail when an expected header is missing", func(t *testing.T) {
		expected := exchange(http.Header{"Authorization": {"Bearer token"}}, nil)

		fake := runWithFakeT(t, func(t testing.TB) { test.ContainsExchange(t, exchanges, expected) })

		assert.True(t, fake.failed)
	})
	t.Run("should fail when an expected header has another value", func(t *testing.T) {
		expected := exchange(nil, http.Header{"Content-Type": {"text/plain"}})

		fake := runWithFakeT(t, func(t testing.TB) { test.ContainsExchange(t, exchanges, expected) })

		assert.True(t, fake.failed)
	})
	t.Run("should show only the headers that the exchange has when it fails", func(t *testing.T) {
		expected := exchange(http.Header{"Content-Type": {"application/json"}}, nil)

		fake := runWithFakeT(t, func(t testing.TB) { test.ContainsExchange(t, exchanges, expected) })

		assert.Contains(t, fake.output, `Header:http.Header{"Content-Type":[]string{"text/plain"}}`)
		assert.NotContains(t, fake.output, "User-Agent")
		assert.NotContains(t, fake.output, "Location")
	})
	t.Run("should fail when there are no exchanges", func(t *testing.T) {
		expected := exchange(nil, nil)

		fake := runWithFakeT(t, func(t testing.TB) { test.ContainsExchange(t, nil, expected) })

		assert.True(t, fake.failed)
		assert.Contains(t, fake.output, "The exchanges are: none")
	})
	t.Run("should not change the exchanges", func(t *testing.T) {
		expected := exchange(http.Header{"content-type": {"text/plain"}}, nil)

		test.ContainsExchange(t, exchanges, expected)

		assert.Equal(t, http.Header{"content-type": {"text/plain"}}, expected.Request.Header)
		assert.Equal(t, http.Header{"Content-Type": {"text/plain"}, "User-Agent": {"Go-http-client/1.1"}}, exchanges[1].Request.Header)
	})
	t.Run("should pass when the exchange has the same headers with StrictHeaders", func(t *testing.T) {
		expected := exchange(
			http.Header{"Content-Type": {"text/plain"}, "User-Agent": {"Go-http-client/1.1"}},
			http.Header{"Content-Type": {"application/json"}, "Location": {"/messages/1"}},
		)

		actual := test.ContainsExchange(t, exchanges, expected, test.StrictHeaders)

		assert.True(t, actual)
	})
	t.Run("should fail when the exchange has only some of the headers with StrictHeaders", func(t *testing.T) {
		expected := exchange(http.Header{"Content-Type": {"text/plain"}}, http.Header{"Location": {"/messages/1"}})

		fake := runWithFakeT(t, func(t testing.TB) { test.ContainsExchange(t, exchanges, expected, test.StrictHeaders) })

		assert.True(t, fake.failed)
	})
	t.Run("should compare the header names case-insensitively with StrictHeaders", func(t *testing.T) {
		expected := exchange(
			http.Header{"content-type": {"text/plain"}, "USER-AGENT": {"Go-http-client/1.1"}},
			http.Header{"content-type": {"application/json"}, "LOCATION": {"/messages/1"}},
		)

		actual := test.ContainsExchange(t, exchanges, expected, test.StrictHeaders)

		assert.True(t, actual)
	})
	t.Run("should show all the headers when it fails with StrictHeaders", func(t *testing.T) {
		expected := exchange(http.Header{"Content-Type": {"text/plain"}}, nil)

		fake := runWithFakeT(t, func(t testing.TB) { test.ContainsExchange(t, exchanges, expected, test.StrictHeaders) })

		assert.Contains(t, fake.output, `Header:http.Header{"Content-Type":[]string{"text/plain"}, "User-Agent":[]string{"Go-http-client/1.1"}}`)
		assert.Contains(t, fake.output, `"Location":[]string{"/messages/1"}`)
	})
}

func TestAssertRequest(t *testing.T) {
	request := exchange(http.Header{"Content-Type": {"text/plain"}, "User-Agent": {"Go-http-client/1.1"}}, nil).Request

	t.Run("should pass when the request has the expected headers and more", func(t *testing.T) {
		expected := exchange(http.Header{"Content-Type": {"text/plain"}}, nil).Request

		actual := test.AssertRequest(t, expected, request)

		assert.True(t, actual)
	})
	t.Run("should compare the header names case-insensitively", func(t *testing.T) {
		expected := exchange(http.Header{"content-type": {"text/plain"}}, nil).Request

		actual := test.AssertRequest(t, expected, request)

		assert.True(t, actual)
	})
	t.Run("should fail and show only the expected headers when a header has another value", func(t *testing.T) {
		expected := exchange(http.Header{"Content-Type": {"application/json"}}, nil).Request
		var actual bool

		fake := runWithFakeT(t, func(t testing.TB) { actual = test.AssertRequest(t, expected, request) })

		assert.False(t, actual)
		assert.True(t, fake.failed)
		assert.Contains(t, fake.output, "text/plain")
		assert.NotContains(t, fake.output, "User-Agent")
	})
	t.Run("should fail when the body differs", func(t *testing.T) {
		expected := exchange(nil, nil).Request
		expected.Body = "goodbye"

		fake := runWithFakeT(t, func(t testing.TB) { test.AssertRequest(t, expected, request) })

		assert.True(t, fake.failed)
	})
	t.Run("should pass when the request has the same headers with StrictHeaders", func(t *testing.T) {
		expected := exchange(http.Header{"Content-Type": {"text/plain"}, "User-Agent": {"Go-http-client/1.1"}}, nil).Request

		actual := test.AssertRequest(t, expected, request, test.StrictHeaders)

		assert.True(t, actual)
	})
	t.Run("should fail and show all the headers when the request has more headers with StrictHeaders", func(t *testing.T) {
		expected := exchange(http.Header{"Content-Type": {"text/plain"}}, nil).Request

		fake := runWithFakeT(t, func(t testing.TB) { test.AssertRequest(t, expected, request, test.StrictHeaders) })

		assert.True(t, fake.failed)
		assert.Contains(t, fake.output, "User-Agent")
	})
}

func TestAssertResponse(t *testing.T) {
	t.Run("should pass when the response has the expected headers and more", func(t *testing.T) {
		expected := exchange(nil, http.Header{"Content-Type": {"application/json"}}).Response
		response := httpResponse(http.Header{"Content-Type": {"application/json"}, "Date": {"Tue, 01 Dec 2026 09:20:00 GMT"}})

		actual := test.AssertResponse(t, expected, response)

		assert.True(t, actual)
	})
	t.Run("should compare the header names case-insensitively", func(t *testing.T) {
		expected := exchange(nil, http.Header{"content-type": {"application/json"}}).Response
		response := httpResponse(http.Header{"Content-Type": {"application/json"}})

		actual := test.AssertResponse(t, expected, response)

		assert.True(t, actual)
	})
	t.Run("should fail and show only the expected headers when a header has another value", func(t *testing.T) {
		expected := exchange(nil, http.Header{"Content-Type": {"text/plain"}}).Response
		response := httpResponse(http.Header{"Content-Type": {"application/json"}, "Date": {"Tue, 01 Dec 2026 09:20:00 GMT"}})
		var actual bool

		fake := runWithFakeT(t, func(t testing.TB) { actual = test.AssertResponse(t, expected, response) })

		assert.False(t, actual)
		assert.True(t, fake.failed)
		assert.Contains(t, fake.output, "application/json")
		assert.NotContains(t, fake.output, "Date")
	})
	t.Run("should fail when the status code differs", func(t *testing.T) {
		expected := exchange(nil, nil).Response
		expected.StatusCode = http.StatusOK
		response := httpResponse(nil)

		fake := runWithFakeT(t, func(t testing.TB) { test.AssertResponse(t, expected, response) })

		assert.True(t, fake.failed)
	})
	t.Run("should pass when the response has the same headers with StrictHeaders", func(t *testing.T) {
		expected := exchange(nil, http.Header{"Content-Type": {"application/json"}, "Location": {"/messages/1"}}).Response
		response := httpResponse(http.Header{"Content-Type": {"application/json"}, "Location": {"/messages/1"}})

		actual := test.AssertResponse(t, expected, response, test.StrictHeaders)

		assert.True(t, actual)
	})
	t.Run("should fail and show all the headers when the response has more headers with StrictHeaders", func(t *testing.T) {
		expected := exchange(nil, http.Header{"Content-Type": {"application/json"}}).Response
		response := httpResponse(http.Header{"Content-Type": {"application/json"}, "Date": {"Tue, 01 Dec 2026 09:20:00 GMT"}})

		fake := runWithFakeT(t, func(t testing.TB) { test.AssertResponse(t, expected, response, test.StrictHeaders) })

		assert.True(t, fake.failed)
		assert.Contains(t, fake.output, "Date")
	})
	t.Run("should replace the body so it can be read again", func(t *testing.T) {
		expected := exchange(nil, nil).Response
		response := httpResponse(nil)

		test.AssertResponse(t, expected, response)

		assert.Equal(t, `{"id":1}`, test.ReadAll(t, response.Body))
	})
	t.Run("should close the body", func(t *testing.T) {
		expected := exchange(nil, nil).Response
		body := &closeRecorder{Reader: strings.NewReader(`{"id":1}`)}
		response := &http.Response{StatusCode: http.StatusCreated, Body: body}

		test.AssertResponse(t, expected, response)

		assert.True(t, body.closed)
	})
	t.Run("should fail when the response is nil", func(t *testing.T) {
		expected := exchange(nil, nil).Response
		var actual bool

		fake := runWithFakeT(t, func(t testing.TB) { actual = test.AssertResponse(t, expected, nil) })

		assert.False(t, actual)
		assert.True(t, fake.failed)
	})
	t.Run("should fail when the body can't be read", func(t *testing.T) {
		expected := exchange(nil, nil).Response
		response := &http.Response{StatusCode: http.StatusCreated, Body: io.NopCloser(iotest.ErrReader(assert.AnError))}

		fake := runWithFakeT(t, func(t testing.TB) { test.AssertResponse(t, expected, response) })

		assert.True(t, fake.failed)
		assert.Contains(t, fake.output, assert.AnError.Error())
	})
	t.Run("should ignore the headers that a server adds by itself", func(t *testing.T) {
		expected := exchange(nil, http.Header{"Content-Type": {"application/json"}}).Response
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			w.Write([]byte(`{"id":1}`))
		}))
		defer server.Close()
		response, err := server.Client().Get(server.URL + "/messages")
		require.NoError(t, err)

		actual := test.AssertResponse(t, expected, response)

		assert.True(t, actual)
	})
}

func exchange(requestHeader http.Header, responseHeader http.Header) test.Exchange {
	return test.Exchange{
		Request:  test.Request{Method: http.MethodPost, RequestURI: "/messages", Header: requestHeader, Body: "hello"},
		Response: test.Response{StatusCode: http.StatusCreated, Header: responseHeader, Body: `{"id":1}`},
	}
}

func httpResponse(header http.Header) *http.Response {
	return &http.Response{StatusCode: http.StatusCreated, Header: header, Body: io.NopCloser(strings.NewReader(`{"id":1}`))}
}
