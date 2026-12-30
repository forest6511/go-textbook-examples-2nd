package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// #region recovery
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

// #endregion

// #region recorder
func TestRecorderKeepsFirstStatus(t *testing.T) {
	rec := &recorder{ResponseWriter: httptest.NewRecorder()}
	if _, err := rec.Write([]byte("本文")); err != nil {
		t.Fatal(err)
	}
	rec.WriteHeader(http.StatusNotFound)
	if rec.status != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.status)
	}
}

// #endregion
