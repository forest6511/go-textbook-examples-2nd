package main

import "fmt"

func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

func main() {
	fmt.Println(sum(1, 2, 3))
	fmt.Println(sum())

	prices := []int{120, 80, 300}
	fmt.Println(sum(prices...)) // スライスを渡す
}
