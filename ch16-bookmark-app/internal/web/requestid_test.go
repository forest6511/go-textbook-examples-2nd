package web

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequestIDInLog(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(LogHandler{slog.NewTextHandler(&buf, nil)})
	logger = logger.With("app", "bm")
	h := requestID(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			logger.InfoContext(r.Context(), "テスト")
		}))
	r := httptest.NewRequestWithContext(t.Context(),
		http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	id := w.Header().Get("X-Request-ID")
	log := buf.String()
	if id == "" || !strings.Contains(log, "request_id="+id) {
		t.Errorf("ID = %q, ログ = %s", id, log)
	}
}
