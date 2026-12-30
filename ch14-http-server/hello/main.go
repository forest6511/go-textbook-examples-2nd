package main

import (
	"fmt"
	"net/http"
)

func hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "こんにちは")
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /hello", hello)

	fmt.Println("http://localhost:8000/hello を開いてください")
	err := http.ListenAndServe("localhost:8000", mux)
	fmt.Println("エラー:", err)
}
