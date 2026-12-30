package web

import (
	"log/slog"
	"net/http"
	"time"
)

// #region logging
// recorder は、送ったステータスコードを覚えておく
type recorder struct {
	http.ResponseWriter
	status int
}

func (r *recorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func logging(next http.Handler) http.Handler {
	h := func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &recorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		slog.Info("リクエスト",
			"method", r.Method, "path", r.URL.Path,
			"status", rec.status, "time", time.Since(start))
	}
	return http.HandlerFunc(h)
}

// #endregion

// #region recovery
func recovery(next http.Handler) http.Handler {
	h := func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				slog.Error("panic", "value", v, "path", r.URL.Path)
				writeJSON(w, http.StatusInternalServerError,
					map[string]string{"error": internalError})
			}
		}()
		next.ServeHTTP(w, r)
	}
	return http.HandlerFunc(h)
}

// #endregion
