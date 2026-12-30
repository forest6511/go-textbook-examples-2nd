package main

import "fmt"

type Number interface {
	int | float64 // ~ が無い
}

func sum[T Number](list []T) T {
	var total T
	for _, v := range list {
		total += v
	}
	return total
}

type Yen int

func main() {
	fmt.Println(sum([]Yen{980, 1200}))
}
