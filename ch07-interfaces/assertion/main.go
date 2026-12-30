package main

import "fmt"

func main() {
	var v any = 10

	n, ok := v.(int)
	fmt.Println(n+1, ok)

	s, ok := v.(string)
	fmt.Printf("%q %v\n", s, ok)
}
