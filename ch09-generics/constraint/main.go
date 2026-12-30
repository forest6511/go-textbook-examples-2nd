package main

import "fmt"

type Number interface {
	~int | ~float64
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
	fmt.Println(sum([]int{1, 2, 3}))
	fmt.Println(sum([]float64{0.5, 1.5}))
	fmt.Println(sum([]Yen{980, 1200}))
}
