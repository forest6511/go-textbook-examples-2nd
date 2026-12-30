package main

import (
	"context"
	"fmt"
	"sync"
)

// #region main
func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var s Store = NewMemoryStore()

	var wg sync.WaitGroup
	for i := range 100 {
		wg.Go(func() {
			b := Bookmark{
				Title: fmt.Sprintf("ページ%d", i),
				URL:   "https://example.com/",
			}
			if _, err := s.Add(ctx, b); err != nil {
				fmt.Println("エラー:", err)
			}
		})
	}
	wg.Wait()

	list, err := s.List(ctx)
	fmt.Println(len(list), err)

	cancel()
	_, err = s.List(ctx)
	fmt.Println(err)
}

// #endregion
