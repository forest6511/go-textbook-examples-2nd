package main

// #region check
import (
	"context"
	"fmt"
	"net/http"
	"sync"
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

// #region all
type Result struct {
	URL    string
	Status string
	Err    error
}

func checkAll(
	ctx context.Context, urls []string, limit int,
) []Result {
	results := make([]Result, len(urls))
	slots := make(chan struct{}, limit)

	var wg sync.WaitGroup
	for i, url := range urls {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()

			ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()
			status, err := check(ctx, url)
			results[i] = Result{URL: url, Status: status, Err: err}
		})
	}
	wg.Wait()
	return results
}

// #endregion

// #region main
func main() {
	urls := []string{
		"https://go.dev/",
		"https://pkg.go.dev/",
		"https://go.dev/no-such-page",
		"https://no-such-host.invalid/",
	}
	for _, r := range checkAll(context.Background(), urls, 3) {
		if r.Err != nil {
			fmt.Println("失敗:", r.Err)
			continue
		}
		fmt.Println(r.Status, r.URL)
	}
}

// #endregion
