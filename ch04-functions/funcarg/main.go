package main

import "fmt"

// check は、数を受け取って残すかどうかを返す関数
type check func(int) bool

func filter(nums []int, keep check) []int {
	var result []int
	for _, n := range nums {
		if keep(n) {
			result = append(result, n)
		}
	}
	return result
}

func isEven(n int) bool { return n%2 == 0 }

func main() {
	nums := []int{1, 2, 3, 4, 5, 6}
	fmt.Println(filter(nums, isEven))

	// 名前を付けずに、その場で関数を書く
	fmt.Println(filter(nums, func(n int) bool { return n > 4 }))
}
