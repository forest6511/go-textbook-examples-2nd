package main

import "fmt"

func removeAt(s []int, i int) []int {
	out := make([]int, 0, len(s)-1)
	out = append(out, s[:i]...)
	return append(out, s[i+1:]...)
}

func main() {
	nums := []int{10, 20, 30, 40}
	fmt.Println(removeAt(nums, 1))
	fmt.Println(nums)
}
