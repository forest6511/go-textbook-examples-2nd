package main

import "fmt"

func main() {
	nums := []int{10, 20, 30, 40, 50}
	part := nums[1:3] // 添字1から、3の手前まで
	fmt.Println("part:", part, "len:", len(part), "cap:", cap(part))

	part[0] = 99
	fmt.Println("part:", part)
	fmt.Println("nums:", nums)
}
