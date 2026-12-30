package main

import (
	"fmt"
	"net/http"
	"strconv"
)

func add(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	a, errA := strconv.Atoi(q.Get("a"))
	b, errB := strconv.Atoi(q.Get("b"))
	if errA != nil || errB != nil {
		http.Error(w, "整数にしてください", http.StatusBadRequest)
		return
	}
	fmt.Fprintln(w, a+b)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /add", add)

	err := http.ListenAndServe("localhost:8000", mux)
	fmt.Println("エラー:", err)
}
