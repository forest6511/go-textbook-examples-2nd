package main

import (
	"fmt"
	"net/http"
)

func check(url string) (string, error) {
	resp, err := http.Get(url)
	if err != nil {
		return "", fmt.Errorf("応答を受け取る: %w", err)
	}
	defer resp.Body.Close()

	return resp.Status, nil
}

func main() {
	fmt.Println(check("https://go.dev/"))
	fmt.Println(check("https://go.dev/no-such-page"))
	fmt.Println(check("https://no-such-host.invalid/"))
}
