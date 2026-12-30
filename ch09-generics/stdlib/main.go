package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	stock := map[string]int{"みかん": 5, "りんご": 2, "ぶどう": 8}

	names := slices.Sorted(maps.Keys(stock))
	fmt.Println(names)

	i := slices.IndexFunc(names, func(s string) bool {
		return stock[s] < 3
	})
	fmt.Println(i, names[i])
}
