package gfrpc

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
	"testing"
)

// recordingTransport answers every request with an empty 200 response and
// counts the requests that reached it.
type recordingTransport struct {
	calls int
	body  func() io.ReadCloser
}

func (rt *recordingTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	rt.calls++
	body := io.NopCloser(strings.NewReader(""))
	if rt.body != nil {
		body = rt.body()
	}
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: body, Request: r}, nil
}

// A request body that cannot be encoded must stop the call before anything
// is sent upstream, instead of sending a request with an empty parameter.
func TestExecuteRejectsUnencodableParams(t *testing.T) {
	rt := &recordingTransport{}
	c := &Client{httpClient: &http.Client{Transport: rt}}

	_, err := c.Execute(context.Background(), "/finance/", []RPCRequest{
		{ID: MethodQuote, Params: []any{make(chan int)}},
	})
	if err == nil {
		t.Error("Execute returned no error for an unencodable parameter")
	}
	if rt.calls != 0 {
		t.Errorf("%d request(s) reached upstream, want 0", rt.calls)
	}
}

type failingCloser struct {
	io.Reader
	err error
}

func (f failingCloser) Close() error { return f.err }

// A failed close of the upstream response body must be reported, not dropped.
func TestExecuteLogsBodyCloseError(t *testing.T) {
	closeErr := errors.New("sentinel close failure")
	rt := &recordingTransport{body: func() io.ReadCloser {
		return failingCloser{Reader: strings.NewReader(""), err: closeErr}
	}}
	c := &Client{httpClient: &http.Client{Transport: rt}}

	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(prev) })

	if _, err := c.Execute(context.Background(), "/finance/", []RPCRequest{MarketIndicesRequest()}); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if !strings.Contains(buf.String(), closeErr.Error()) {
		t.Errorf("log %q does not report the close error %q", buf.String(), closeErr)
	}
}
