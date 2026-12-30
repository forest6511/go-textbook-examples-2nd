package main

import "fmt"

func double(n int) int { return n * 2 }
func square(n int) int { return n * n }

func main() {
	f := double
	fmt.Println(f(5))

	f = square
	fmt.Println(f(5))
	fmt.Printf("%T\n", f)
}
