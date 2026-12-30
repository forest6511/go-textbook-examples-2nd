package main

import (
	"fmt"
	"net/http"
)

func wrong(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "見つかりません")
	w.WriteHeader(http.StatusNotFound)
}

func right(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	fmt.Fprintln(w, "見つかりません")
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /wrong", wrong)
	mux.HandleFunc("GET /right", right)

	err := http.ListenAndServe("localhost:8000", mux)
	fmt.Println("エラー:", err)
}
