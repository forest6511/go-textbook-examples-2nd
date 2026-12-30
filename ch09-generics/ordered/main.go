package main

import (
	"cmp"
	"fmt"
)

func largest[T cmp.Ordered](first T, rest ...T) T {
	result := first
	for _, v := range rest {
		if v > result {
			result = v
		}
	}
	return result
}

func main() {
	fmt.Println(largest(3, 8, 5))
	fmt.Println(largest("fig", "apple", "melon"))
}
