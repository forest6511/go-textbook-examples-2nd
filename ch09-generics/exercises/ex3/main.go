package main

import (
	"fmt"
	"iter"
)

func countdown(from int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for n := from; n >= 1; n-- {
			if !yield(n) {
				return
			}
		}
	}
}

func main() {
	for n := range countdown(3) {
		fmt.Println(n)
	}
}
