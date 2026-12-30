package main

import "fmt"

func main() {
	nums := []int{10, 20, 30, 40, 50}
	part := nums[1:3]

	part = append(part, 99)
	fmt.Println("part:", part)
	fmt.Println("nums:", nums)
}
