package main

import (
	"fmt"
	"iter"
)

// evens は、0から limit までの偶数を順に渡す
func evens(limit int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for n := 0; n <= limit; n += 2 {
			if !yield(n) {
				return // 受け取る側が break した
			}
		}
	}
}

func main() {
	for n := range evens(10) {
		if n > 6 {
			break
		}
		fmt.Println(n)
	}
}
