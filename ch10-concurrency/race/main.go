package main

import (
	"fmt"
	"sync"
)

func main() {
	count := 0
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			for range 10000 {
				count++
			}
		})
	}
	wg.Wait()
	fmt.Println(count)
}
