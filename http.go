package test

import (
	"bytes"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Exchange is a request and the response to it, as recorded by HttpRecorder.
//
// Example:
//
//	test.ContainsExchange(t, recorder.Exchanges(), test.Exchange{
//		Request:  test.Request{Method: http.MethodDelete, RequestURI: "/messages/1"},
//		Response: test.Response{StatusCode: http.StatusNoContent},
//	})
type Exchange struct {
	Request  Request
	Response Response
}

// Request is a request that HttpRecorder recorded. Header holds all headers of
// the request except Host, like the Header of an http.Request, and is nil when
// the request has no headers.
//
// Example:
//
//	assert.Equal(t, http.MethodPost, request.Method)
//	assert.Equal(t, "Bearer token", request.Header.Get("Authorization"))
//	assert.Equal(t, "hello", request.Body)
type Request struct {
	Method     string
	RequestURI string
	Header     http.Header
	Body       string
}

// Response is a response that HttpRecorder recorded, or the expected response
// for AssertResponse. Header holds the headers that the handler wrote, with the
// Content-Type detected from the body when the handler did not set one. Headers
// that the server adds, like Date, are not in it. Header is nil when the
// response has no headers.
//
// Example:
//
//	assert.Equal(t, test.Response{
//		StatusCode: http.StatusCreated,
//		Header:     http.Header{"Content-Type": {"application/json"}},
//		Body:       `{"id":1}`,
//	}, response)
type Response struct {
	StatusCode int
	Header     http.Header
	Body       string
}

// HttpRecorder records the requests that pass through its middleware together
// with the responses to them, to assert on them afterwards. It is safe for
// concurrent use.
//
// Example:
//
//	recorder := test.NewHttpRecorder(t)
//	server := httptest.NewServer(recorder.Middleware(nil))
//	defer server.Close()
//
//	err := NewClient(server.Client(), "token").Send(server.URL+"/messages", "hello")
//
//	assert.NoError(t, err)
//	test.ContainsExchange(t, recorder.Exchanges(), test.Exchange{
//		Request:  test.Request{Method: http.MethodPost, RequestURI: "/messages", Header: http.Header{"Authorization": {"Bearer token"}}, Body: "hello"},
//		Response: test.Response{StatusCode: http.StatusOK},
//	})
type HttpRecorder struct {
	t         testing.TB
	mutex     sync.Mutex
	exchanges []Exchange
}

// NewHttpRecorder returns an HttpRecorder that fails the test when its
// middleware can't read the body of a request.
//
// Example:
//
//	recorder := test.NewHttpRecorder(t)
//	server := httptest.NewServer(recorder.Middleware(NewRouter()))
//	defer server.Close()
func NewHttpRecorder(t testing.TB) *HttpRecorder {
	return &HttpRecorder{t: t}
}

// Middleware returns a handler that passes every request on to next and records
// it together with the response of next. When next is nil, it answers every
// request with an empty 200 OK, to stand in for the server of a client under
// test. When the body of a request can't be read, it answers with 500 Internal
// Server Error. The response of next is buffered, so streaming responses and
// hijacked connections, like WebSockets, don't work through the middleware.
//
// Example:
//
//	recorder := test.NewHttpRecorder(t)
//	server := httptest.NewTLSServer(recorder.Middleware(nil))
//	defer server.Close()
//
//	client := NewClient(server.URL, server.Certificate())
func (r *HttpRecorder) Middleware(next http.Handler) http.Handler {
	if next == nil {
		next = http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})
	}
	return http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		body, err := io.ReadAll(request.Body)
		if err != nil {
			r.t.Errorf("failed to read the body of request %s %s: %v", request.Method, request.RequestURI, err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		exchange := Exchange{Request: Request{
			Method:     request.Method,
			RequestURI: request.RequestURI,
			Header:     canonicalHeader(request.Header),
			Body:       string(body),
		}}
		request.Body = io.NopCloser(bytes.NewReader(body))
		buffer := httptest.NewRecorder()
		next.ServeHTTP(buffer, request)
		response := buffer.Result()
		exchange.Response = Response{
			StatusCode: response.StatusCode,
			Header:     canonicalHeader(response.Header),
			Body:       buffer.Body.String(),
		}
		// Record before answering, so the exchange is there as soon as the
		// client has the response.
		r.record(exchange)
		maps.Copy(w.Header(), response.Header)
		w.WriteHeader(response.StatusCode)
		w.Write(buffer.Body.Bytes())
	})
}

// Exchanges returns the exchanges recorded so far, in the order in which they
// were recorded. An exchange is recorded before its response is sent, so it is
// there as soon as the client has the response.
//
// Example:
//
//	client.SendAsync("hello")
//
//	require.True(t, test.WaitFor(func() bool { return len(recorder.Exchanges()) == 1 }))
//	assert.Equal(t, "hello", recorder.Exchanges()[0].Request.Body)
func (r *HttpRecorder) Exchanges() []Exchange {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return slices.Clone(r.exchanges)
}

func (r *HttpRecorder) record(exchange Exchange) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.exchanges = append(r.exchanges, exchange)
}

// canonicalHeader returns a copy of header with canonical header names, or nil
// when header is empty.
func canonicalHeader(header http.Header) http.Header {
	result := make(http.Header, len(header))
	for name, values := range header {
		result[http.CanonicalHeaderKey(name)] = slices.Clone(values)
	}
	return nilIfEmpty(result)
}

// nilIfEmpty returns nil for an empty header, so that an empty header equals
// one that is left out.
func nilIfEmpty(header http.Header) http.Header {
	if len(header) == 0 {
		return nil
	}
	return header
}

// Assertions

// AssertOption changes how ContainsExchange, AssertRequest and AssertResponse
// compare requests and responses.
//
// Example:
//
//	test.AssertRequest(t, expected, recorder.Exchanges()[0].Request, test.StrictHeaders)
type AssertOption int

// StrictHeaders makes ContainsExchange, AssertRequest and AssertResponse
// compare the headers strictly: the actual request or response must have
// exactly the headers of the expected one, so also the headers that an HTTP
// client or server adds by itself, like User-Agent and Date.
//
// Example:
//
//	test.ContainsExchange(t, recorder.Exchanges(), test.Exchange{
//		Request:  test.Request{Method: http.MethodGet, RequestURI: "/health", Header: http.Header{"Accept-Encoding": {"gzip"}, "User-Agent": {"Go-http-client/1.1"}}},
//		Response: test.Response{StatusCode: http.StatusOK},
//	}, test.StrictHeaders)
const StrictHeaders AssertOption = 1

// ContainsExchange asserts that exchanges contains exchange, like
// assert.Contains, and returns whether it does. The other exchanges and the
// order of the exchanges don't matter, like when a client sends several
// requests at the same time. The headers are compared leniently: every header
// of exchange must have the same values in the matching exchange, but the
// matching exchange may have more headers, like the User-Agent that an HTTP
// client adds by itself. With StrictHeaders, the matching exchange must have
// exactly the headers of exchange. Header names are compared
// case-insensitively. The failure message lists the exchanges with only the
// headers that are compared.
//
// Example:
//
//	notifier.NotifyAll("hello", "goodbye")
//
//	test.ContainsExchange(t, recorder.Exchanges(), test.Exchange{
//		Request:  test.Request{Method: http.MethodPost, RequestURI: "/messages", Header: http.Header{"Content-Type": {"text/plain"}}, Body: "goodbye"},
//		Response: test.Response{StatusCode: http.StatusOK},
//	})
func ContainsExchange(t testing.TB, exchanges []Exchange, exchange Exchange, options ...AssertOption) bool {
	t.Helper()
	exchange.Request.Header = canonicalHeader(exchange.Request.Header)
	exchange.Response.Header = canonicalHeader(exchange.Response.Header)
	exchanges = slices.Clone(exchanges)
	for i := range exchanges {
		exchanges[i].Request.Header = comparedHeader(exchanges[i].Request.Header, exchange.Request.Header, options)
		exchanges[i].Response.Header = comparedHeader(exchanges[i].Response.Header, exchange.Response.Header, options)
	}
	if slices.ContainsFunc(exchanges, func(actual Exchange) bool { return assert.ObjectsAreEqual(exchange, actual) }) {
		return true
	}
	message := fmt.Sprintf("Exchange not found: %#v\nThe exchanges are:", exchange)
	for _, actual := range exchanges {
		message += fmt.Sprintf("\n\t%#v", actual)
	}
	if len(exchanges) == 0 {
		message += " none"
	}
	return assert.Fail(t, message)
}

// AssertRequest asserts that actual equals expected, like assert.Equal, and
// returns whether it does. The headers are compared leniently: every header of
// expected must have the same values in actual, but actual may have more
// headers, like the User-Agent that an HTTP client adds by itself. With
// StrictHeaders, actual must have exactly the headers of expected. Header
// names are compared case-insensitively. The failure message leaves out the
// headers that are not compared.
//
// Example:
//
//	err := NewClient(server.Client(), "token").Send(server.URL+"/messages", "hello")
//
//	assert.NoError(t, err)
//	require.Len(t, recorder.Exchanges(), 1)
//	test.AssertRequest(t, test.Request{
//		Method:     http.MethodPost,
//		RequestURI: "/messages",
//		Header:     http.Header{"Authorization": {"Bearer token"}},
//		Body:       "hello",
//	}, recorder.Exchanges()[0].Request)
func AssertRequest(t testing.TB, expected Request, actual Request, options ...AssertOption) bool {
	t.Helper()
	expected.Header = canonicalHeader(expected.Header)
	actual.Header = comparedHeader(actual.Header, expected.Header, options)
	return assert.Equal(t, expected, actual)
}

// AssertResponse asserts that the status code, headers and body of actual equal
// those of expected, like assert.Equal, and returns whether they do. The
// headers are compared leniently: every header of expected must have the same
// values in actual, but actual may have more headers, like the Date and
// Content-Length that a server adds by itself. With StrictHeaders, actual must
// have exactly the headers of expected, which suits the Result of an
// httptest.ResponseRecorder better than the response of a server. Header names
// are compared case-insensitively. The failure message leaves out the headers
// that are not compared. AssertResponse reads the body of actual and replaces
// it with what it read, so the body can still be read afterwards.
//
// Example:
//
//	response, err := server.Client().Get(server.URL + "/messages/1")
//
//	assert.NoError(t, err)
//	test.AssertResponse(t, test.Response{
//		StatusCode: http.StatusOK,
//		Header:     http.Header{"Content-Type": {"application/json"}},
//		Body:       `{"id":1}`,
//	}, response)
func AssertResponse(t testing.TB, expected Response, actual *http.Response, options ...AssertOption) bool {
	t.Helper()
	if !assert.NotNil(t, actual) {
		return false
	}
	body, err := io.ReadAll(actual.Body)
	actual.Body.Close()
	actual.Body = io.NopCloser(bytes.NewReader(body))
	if !assert.NoError(t, err, "failed to read the body of the response") {
		return false
	}
	expected.Header = canonicalHeader(expected.Header)
	return assert.Equal(t, expected, Response{
		StatusCode: actual.StatusCode,
		Header:     comparedHeader(actual.Header, expected.Header, options),
		Body:       string(body),
	})
}

// comparedHeader returns the headers of actual that are compared with
// expected, with canonical header names: all of them with StrictHeaders, and
// otherwise only the headers with a name that expected has. The names in
// expected must be canonical.
func comparedHeader(actual http.Header, expected http.Header, options []AssertOption) http.Header {
	actual = canonicalHeader(actual)
	if slices.Contains(options, StrictHeaders) {
		return actual
	}
	result := make(http.Header, len(expected))
	for name := range expected {
		if values, ok := actual[name]; ok {
			result[name] = values
		}
	}
	return nilIfEmpty(result)
}
