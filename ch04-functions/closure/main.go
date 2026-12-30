package main

import "fmt"

func newCounter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

func main() {
	a := newCounter()
	fmt.Println(a(), a(), a())

	b := newCounter()
	fmt.Println(b())
	fmt.Println(a())
}
