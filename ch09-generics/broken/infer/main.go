package main

import "fmt"

func empty[T any]() []T {
	return []T{}
}

func main() {
	fmt.Println(empty())
}
