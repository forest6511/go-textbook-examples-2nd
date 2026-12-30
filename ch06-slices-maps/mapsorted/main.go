package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	scores := map[string]int{"Carol": 85, "Alice": 92, "Bob": 78}

	for _, name := range slices.Sorted(maps.Keys(scores)) {
		fmt.Println(name, scores[name])
	}
}
