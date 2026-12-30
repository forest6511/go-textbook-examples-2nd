package main

import (
	"fmt"
	"net/http"
)

func show(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "番号:", r.PathValue("id"))
}

func form(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "登録画面")
}

func search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	fmt.Fprintf(w, "q=%q page=%q\n", q.Get("q"), q.Get("page"))
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /bookmarks/{id}", show)
	mux.HandleFunc("GET /bookmarks/new", form)
	mux.HandleFunc("GET /search", search)

	err := http.ListenAndServe("localhost:8000", mux)
	fmt.Println("エラー:", err)
}
