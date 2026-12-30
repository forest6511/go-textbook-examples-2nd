package main

import (
	"fmt"
	"sync"
)

func squares(nums []int) []int {
	results := make([]int, len(nums))
	var wg sync.WaitGroup
	for i, n := range nums {
		wg.Go(func() {
			results[i] = n * n
		})
	}
	wg.Wait()
	return results
}

func main() {
	fmt.Println(squares([]int{1, 2, 3, 4}))
}
