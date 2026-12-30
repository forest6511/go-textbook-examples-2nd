// Package web は、ブックマークの画面と API を持つ
package web

import (
	"embed"
	"html/template"
	"net/http"

	"example.com/bm/internal/bookmark"
)

// #region embed

//go:embed templates static
var files embed.FS

var pages = template.Must(
	template.ParseFS(files, "templates/*.html"))

// #endregion

type handler struct {
	store bookmark.Store
}

// #region new
// New は、画面と API をまとめたハンドラを返す
func New(s bookmark.Store) http.Handler {
	h := &handler{store: s}
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.FileServerFS(files))
	mux.HandleFunc("GET /{$}", h.index)
	mux.HandleFunc("GET /bookmarks/new", h.newForm)
	mux.HandleFunc("POST /bookmarks", h.create)
	mux.HandleFunc("GET /bookmarks/{id}/edit", h.editForm)
	mux.HandleFunc("POST /bookmarks/{id}", h.update)
	mux.HandleFunc("POST /bookmarks/{id}/delete", h.remove)

	mux.HandleFunc("GET /api/bookmarks", h.apiList)
	mux.HandleFunc("GET /api/bookmarks/{id}", h.apiGet)
	mux.HandleFunc("POST /api/bookmarks", h.apiAdd)
	mux.HandleFunc("PUT /api/bookmarks/{id}", h.apiUpdate)
	mux.HandleFunc("DELETE /api/bookmarks/{id}", h.apiDelete)

	csrf := http.NewCrossOriginProtection()
	return requestID(logging(recovery(csrf.Handler(mux))))
}

// #endregion
