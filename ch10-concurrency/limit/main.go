package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	start := time.Now()
	slots := make(chan struct{}, 2) // 同時に2つまで

	var wg sync.WaitGroup
	for range 6 {
		wg.Go(func() {
			slots <- struct{}{}        // 空くまで待つ
			defer func() { <-slots }() // 終わったら空ける
			time.Sleep(200 * time.Millisecond)
		})
	}
	wg.Wait()
	fmt.Println(time.Since(start).Round(100 * time.Millisecond))
}
