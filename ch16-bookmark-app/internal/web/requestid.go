package web

import (
	"context"
	"log/slog"
	"net/http"
	"uuid"
)

// #region middleware
// idKey は、context からリクエスト ID を取り出すためのキー
type idKey struct{}

func requestID(next http.Handler) http.Handler {
	h := func(w http.ResponseWriter, r *http.Request) {
		id := uuid.New().String()
		w.Header().Set("X-Request-ID", id)
		ctx := context.WithValue(r.Context(), idKey{}, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
	return http.HandlerFunc(h)
}

// #endregion

// #region log
// LogHandler は、context にリクエスト ID があればログに付ける
type LogHandler struct {
	slog.Handler
}

func (h LogHandler) Handle(
	ctx context.Context, r slog.Record,
) error {
	if id, ok := ctx.Value(idKey{}).(string); ok {
		r.AddAttrs(slog.String("request_id", id))
	}
	return h.Handler.Handle(ctx, r)
}

func (h LogHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return LogHandler{h.Handler.WithAttrs(attrs)}
}

func (h LogHandler) WithGroup(name string) slog.Handler {
	return LogHandler{h.Handler.WithGroup(name)}
}

// #endregion
