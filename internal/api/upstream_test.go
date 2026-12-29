package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kilimcininkoroglu/google-finance-api/internal/gfrpc"
)

// answerFunc returns the testdata fixture that Google sends for the given
// request parameters, or "" when Google sends an empty payload.
type answerFunc func(params []any) string

// fakeGoogle stands in for the batchexecute endpoint. Like the real one, it
// answers an RPC it does not know, or known RPC with the wrong parameters,
// with an empty payload. The fixtures keep the layout of recorded payloads;
// long lists are cut and the names of people are replaced with made-up ones.
type fakeGoogle struct {
	answers map[string]answerFunc
	calls   int
}

func (f *fakeGoogle) RoundTrip(r *http.Request) (*http.Response, error) {
	f.calls++
	entries, err := readBatch(r)
	if err != nil {
		return nil, err
	}

	var rows []any
	for _, e := range entries {
		payload, err := f.payload(e)
		if err != nil {
			return nil, err
		}
		rows = append(rows, []any{"wrb.fr", e.id, payload, nil, nil, nil, "generic"})
	}
	line, err := json.Marshal(rows)
	if err != nil {
		return nil, err
	}
	body := fmt.Sprintf(")]}'\n\n%x\n%s\n", len(line), line)
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{},
		Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
}

func (f *fakeGoogle) payload(e batchEntry) (string, error) {
	answer, ok := f.answers[e.id]
	if !ok {
		return "", nil
	}
	name := answer(e.params)
	if name == "" {
		return "", nil
	}
	data, err := os.ReadFile(filepath.Join("testdata", name))
	return string(data), err
}

type batchEntry struct {
	id     string
	params []any
}

// readBatch decodes the f.req form field: [[[id, paramsJSON, null, tag], ...]].
func readBatch(r *http.Request) ([]batchEntry, error) {
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}
	form, err := url.ParseQuery(string(raw))
	if err != nil {
		return nil, err
	}
	var outer [][][]any
	if err := json.Unmarshal([]byte(form.Get("f.req")), &outer); err != nil {
		return nil, err
	}
	if len(outer) == 0 {
		return nil, fmt.Errorf("empty f.req")
	}
	var entries []batchEntry
	for _, e := range outer[0] {
		if len(e) < 2 {
			return nil, fmt.Errorf("short f.req entry %v", e)
		}
		id, idOK := e[0].(string)
		paramsJSON, paramsOK := e[1].(string)
		if !idOK || !paramsOK {
			return nil, fmt.Errorf("f.req entry %v: id and params must be strings", e)
		}
		var params []any
		if err := json.Unmarshal([]byte(paramsJSON), &params); err != nil {
			return nil, fmt.Errorf("params of %s: %w", id, err)
		}
		entries = append(entries, batchEntry{id: id, params: params})
	}
	return entries, nil
}

// useFakeGoogle routes every gfrpc.Client request to a fakeGoogle. The client
// has no transport of its own, so it uses http.DefaultTransport.
func useFakeGoogle(t *testing.T, answers map[string]answerFunc) *handlers {
	t.Helper()
	h, _ := useCountingGoogle(t, answers)
	return h
}

// useCountingGoogle is useFakeGoogle that also returns the fake, so a test can
// read how many requests reached Google.
func useCountingGoogle(t *testing.T, answers map[string]answerFunc) (*handlers, *fakeGoogle) {
	t.Helper()
	fake := &fakeGoogle{answers: answers}
	prev := http.DefaultTransport
	http.DefaultTransport = fake
	t.Cleanup(func() { http.DefaultTransport = prev })
	return &handlers{client: gfrpc.NewClient()}, fake
}

// paramsEqual compares decoded request parameters with a JSON literal.
func paramsEqual(params []any, want string) bool {
	got, err := json.Marshal(params)
	return err == nil && string(got) == want
}

// newTickerRequest builds a GET request whose {ticker} path value is set, as
// ServeMux does for a /v1/<data>/{ticker} route.
func newTickerRequest(target, ticker string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, target, nil)
	r.SetPathValue("ticker", ticker)
	return r
}

func getJSON(t *testing.T, handler http.HandlerFunc, target string, out any) {
	t.Helper()
	getJSONRequest(t, handler, httptest.NewRequest(http.MethodGet, target, nil), out)
}

// serve runs handler on r and returns the recorded response.
func serve(handler http.HandlerFunc, r *http.Request) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	handler(w, r)
	return w
}

func getJSONRequest(t *testing.T, handler http.HandlerFunc, r *http.Request, out any) {
	t.Helper()
	w := serve(handler, r)
	if w.Code != http.StatusOK {
		t.Fatalf("%s: status %d, body %s", r.URL, w.Code, w.Body.String())
	}
	if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
		t.Fatalf("%s: decode %q: %v", r.URL, w.Body.String(), err)
	}
}
