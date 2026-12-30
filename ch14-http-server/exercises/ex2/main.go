package main

import (
	"fmt"
	"net/http"
)

func hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "こんにちは")
}

func maintenance(on bool, next http.Handler) http.Handler {
	h := func(w http.ResponseWriter, r *http.Request) {
		if on {
			status := http.StatusServiceUnavailable
			http.Error(w, "点検中です", status)
			return
		}
		next.ServeHTTP(w, r)
	}
	return http.HandlerFunc(h)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", hello)
	h := maintenance(true, mux)
	err := http.ListenAndServe("localhost:8000", h)
	fmt.Println("エラー:", err)
}
