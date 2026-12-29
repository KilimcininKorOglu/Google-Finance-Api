package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

// A missing embedded file must not be served as an empty 200 page. The
// landing page follows the contract staticFileHandler already has for a
// missing asset: 404.
func TestWebHandlerWithoutIndexReturnsNotFound(t *testing.T) {
	handler := webHandler(fstest.MapFS{})
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Code != http.StatusNotFound {
		t.Errorf("status is %d, want %d", w.Code, http.StatusNotFound)
	}
}
