package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRecovery(t *testing.T) {
	h := recovery(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			panic("テスト用")
		}))
	r := httptest.NewRequestWithContext(t.Context(),
		http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", w.Code)
	}
}
