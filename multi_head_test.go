package vestigo

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHeadAfterMultipleGetRoutes(t *testing.T) {
	router := NewRouter()
	for _, path := range []string{"/ping", "/test"} {
		router.Get(path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("PONG"))
		})
	}
	for _, path := range []string{"/ping", "/test"} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("HEAD", path, nil))
		if w.Code != http.StatusOK || w.Body.Len() != 0 {
			t.Errorf("HEAD %s: got status %d and %d body bytes", path, w.Code, w.Body.Len())
		}
	}
}
