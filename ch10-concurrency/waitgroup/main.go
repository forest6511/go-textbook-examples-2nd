package main

import (
	"fmt"
	"sync"
	"time"
)

func fetch(name string) string {
	time.Sleep(300 * time.Millisecond)
	return name + ": OK"
}

func main() {
	start := time.Now()
	names := []string{"A", "B", "C"}
	results := make([]string, len(names))

	var wg sync.WaitGroup
	for i, name := range names {
		wg.Go(func() {
			results[i] = fetch(name)
		})
	}
	wg.Wait()

	fmt.Println(results)
	fmt.Println(time.Since(start).Round(100 * time.Millisecond))
}
