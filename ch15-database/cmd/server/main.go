package main

import (
	"context"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"time"

	"example.com/bm/internal/store"
	"example.com/bm/internal/web"
)

// #region run
func run(name string) error {
	bg := context.Background()
	ctx, stop := signal.NotifyContext(bg, os.Interrupt)
	defer stop()

	s, err := store.OpenSQLite(ctx, name)
	if err != nil {
		return err
	}
	defer s.Close()

	// #endregion
	// #region serve
	srv := &http.Server{
		Addr:              "localhost:8000",
		Handler:           web.New(s),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	slog.Info("起動します", "url", "http://"+srv.Addr)

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
		stop() // 2回目の Ctrl+C では、待たずに終わる
	}
	slog.Info("終了します")
	wait, cancel := context.WithTimeout(bg, 10*time.Second)
	defer cancel()
	return srv.Shutdown(wait)
}

// #endregion

// #region main
func main() {
	name := flag.String("db", "bookmarks.db", "データベースのファイル")
	flag.Parse()
	if err := run(*name); err != nil {
		slog.Error("サーバーのエラー", "err", err)
		os.Exit(1)
	}
}

// #endregion
