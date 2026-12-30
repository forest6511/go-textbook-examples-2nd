package main

import "fmt"

func newAdder() func(int) int {
	total := 0
	return func(n int) int {
		total += n
		return total
	}
}

func main() {
	add := newAdder()
	fmt.Println(add(100))
	fmt.Println(add(50))
	fmt.Println(add(-30))
}
