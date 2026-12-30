// Package web は、ブックマークの画面と API を持つ
package web

import (
	"net/http"

	"example.com/bm/internal/bookmark"
)

type handler struct {
	store bookmark.Store
}

// New は、画面と API をまとめたハンドラを返す
func New(s bookmark.Store) http.Handler {
	h := &handler{store: s}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", h.index)
	mux.HandleFunc("POST /bookmarks", h.create)
	mux.HandleFunc("GET /api/bookmarks", h.apiList)
	mux.HandleFunc("GET /api/bookmarks/{id}", h.apiGet)
	mux.HandleFunc("POST /api/bookmarks", h.apiAdd)
	return logging(recovery(mux))
}
