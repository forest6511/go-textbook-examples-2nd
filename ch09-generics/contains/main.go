package main

import "fmt"

func contains[T comparable](list []T, target T) bool {
	for _, v := range list {
		if v == target {
			return true
		}
	}
	return false
}

func main() {
	fmt.Println(contains([]int{1, 2, 3}, 2))
	fmt.Println(contains([]string{"go", "web"}, "db"))
}
