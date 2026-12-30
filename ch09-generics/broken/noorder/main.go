package main

import "fmt"

func largest[T any](a, b T) T {
	if a > b {
		return a
	}
	return b
}

func main() {
	fmt.Println(largest(3, 8))
}
