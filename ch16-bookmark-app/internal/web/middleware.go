package web

import (
	"log/slog"
	"net/http"
	"time"
)

// #region logging
// recorder は、最初に送ったステータスコードを覚えておく
type recorder struct {
	http.ResponseWriter
	status int
}

func (r *recorder) WriteHeader(status int) {
	if r.status == 0 {
		r.status = status
	}
	r.ResponseWriter.WriteHeader(status)
}

func (r *recorder) Write(p []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	return r.ResponseWriter.Write(p)
}

// #endregion

// #region log

func logging(next http.Handler) http.Handler {
	h := func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &recorder{ResponseWriter: w}
		next.ServeHTTP(rec, r)
		slog.InfoContext(r.Context(), "リクエスト",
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
				slog.ErrorContext(r.Context(), "panic",
					"value", v, "path", r.URL.Path)
				writeJSON(w, r, http.StatusInternalServerError,
					map[string]string{"error": internalError})
			}
		}()
		next.ServeHTTP(w, r)
	}
	return http.HandlerFunc(h)
}

// #endregion
