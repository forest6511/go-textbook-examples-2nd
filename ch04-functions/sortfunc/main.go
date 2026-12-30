package main

import (
	"cmp"
	"fmt"
	"slices"
)

func main() {
	words := []string{"banana", "fig", "apple"}

	slices.SortFunc(words, func(a, b string) int {
		return cmp.Compare(len(a), len(b)) // 短い順
	})
	fmt.Println(words)
}
