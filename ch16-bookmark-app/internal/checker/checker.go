// Package checker は、URL が開けるかをまとめて調べる
package checker

import (
	"context"
	"net/http"
	"sync"
	"time"
)

// Result は、1つの URL を調べた結果
type Result struct {
	Status string
	Err    error
}

// #region check
func check(ctx context.Context, url string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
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
// All は、同時に limit 個まで調べ、urls と同じ順に結果を返す
func All(ctx context.Context, urls []string, limit int) []Result {
	results := make([]Result, len(urls))
	slots := make(chan struct{}, limit)
	var wg sync.WaitGroup
	for i, url := range urls {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			status, err := check(ctx, url)
			results[i] = Result{Status: status, Err: err}
		})
	}
	wg.Wait()
	return results
}

// #endregion
