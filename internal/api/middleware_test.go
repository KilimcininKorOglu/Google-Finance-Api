package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// RFC 6797, section 7.2: a host must not send the header over plain HTTP.
func TestStrictTransportSecurityOnlyOverHTTPS(t *testing.T) {
	handler := corsMiddleware(http.NotFoundHandler())
	for proto, want := range map[string]string{
		"https":       "max-age=31536000",
		"http":        "",
		"":            "",
		"https, http": "",
	} {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r.Header.Set("X-Forwarded-Proto", proto)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if got := w.Header().Get("Strict-Transport-Security"); got != want {
			t.Errorf("X-Forwarded-Proto %q: header is %q, want %q", proto, got, want)
		}
	}
}
