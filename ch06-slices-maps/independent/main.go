package main

import (
	"fmt"
	"slices"
)

func main() {
	nums := []int{10, 20, 30, 40, 50}
	part := slices.Clone(nums[1:3])

	part[0] = 77
	part = append(part, 99)
	fmt.Println("part:", part)
	fmt.Println("nums:", nums)
}
