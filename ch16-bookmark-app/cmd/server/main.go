package main

import (
	"cmp"
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"time"

	"example.com/bm/internal/store"
	"example.com/bm/internal/web"
)

// #region config
type config struct {
	addr string
	db   string
}

// loadConfig は、環境変数が無いか空なら、既定の値を使う
func loadConfig() config {
	return config{
		addr: cmp.Or(os.Getenv("BM_ADDR"), "localhost:8000"),
		db:   cmp.Or(os.Getenv("BM_DB"), "bookmarks.db"),
	}
}

// #endregion

// #region run
func run(ctx context.Context, c config) error {
	s, err := store.OpenSQLite(ctx, c.db)
	if err != nil {
		return err
	}
	defer s.Close()
	return serve(ctx, newServer(c.addr, web.New(s)))
}

func main() {
	h := slog.NewTextHandler(os.Stderr, nil)
	slog.SetDefault(slog.New(web.LogHandler{Handler: h}))
	ctx, stop := signal.NotifyContext(
		context.Background(), os.Interrupt)
	defer stop()
	context.AfterFunc(ctx, stop) // 2回目の Ctrl+C で、すぐに終わる
	if err := run(ctx, loadConfig()); err != nil {
		slog.Error("サーバーのエラー", "err", err)
		os.Exit(1)
	}
}

// #endregion

// #region serve
func newServer(addr string, h http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}

func serve(ctx context.Context, srv *http.Server) error {
	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	slog.Info("起動します", "url", "http://"+srv.Addr)
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	slog.Info("終了します")
	wait, cancel := context.WithTimeout(
		context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	return srv.Shutdown(wait)
}

// #endregion
