package main

import "fmt"

type Pair[K comparable, V any] struct {
	Key   K
	Value V
}

func find[K comparable, V any](pairs []Pair[K, V], key K) (V, bool) {
	for _, p := range pairs {
		if p.Key == key {
			return p.Value, true
		}
	}
	var zero V
	return zero, false
}

func main() {
	pairs := []Pair[string, int]{{"みかん", 120}, {"りんご", 180}}
	fmt.Println(find(pairs, "りんご"))
	fmt.Println(find(pairs, "ぶどう"))
}
