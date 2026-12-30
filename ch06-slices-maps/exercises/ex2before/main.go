package main

import "fmt"

func removeAt(s []int, i int) []int {
	return append(s[:i], s[i+1:]...)
}

func main() {
	nums := []int{10, 20, 30, 40}
	fmt.Println(removeAt(nums, 1))
	fmt.Println(nums)
}
