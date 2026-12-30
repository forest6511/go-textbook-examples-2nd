package main

import "fmt"

func minMax(nums []int) (lowest, highest int) {
	lowest, highest = nums[0], nums[0]
	for _, n := range nums {
		lowest = min(lowest, n)
		highest = max(highest, n)
	}
	return lowest, highest
}

func main() {
	lowest, highest := minMax([]int{8, 3, 12, 5})
	fmt.Println(lowest, highest)
}
