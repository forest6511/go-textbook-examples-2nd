// #region def
package main

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

func check(ctx context.Context, url string) (string, error) {
	req, err := http.NewRequestWithContext(
		ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	return resp.Status, nil
}

// #endregion

// #region use
func main() {
	ctx, cancel := context.WithTimeout(
		context.Background(), time.Millisecond)
	defer cancel()

	_, err := check(ctx, "https://go.dev/")
	fmt.Println(err)
}

// #endregion
