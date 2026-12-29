package gfrpc

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

// recordingTransport answers every request with an empty 200 response and
// counts the requests that reached it.
type recordingTransport struct {
	calls int
}

func (rt *recordingTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	rt.calls++
	body := io.NopCloser(strings.NewReader(""))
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
