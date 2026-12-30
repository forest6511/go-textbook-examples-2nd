package main

import "fmt"

// #region funcs
func setFirst(s []int) {
	s[0] = 99
}

func addLost(s []int) {
	s = append(s, 40)
	fmt.Println("関数の中:", s)
}

func add(s []int) []int {
	return append(s, 40)
}

// #endregion

// #region main
func main() {
	nums := []int{10, 20, 30}

	setFirst(nums)
	fmt.Println("setFirst の後:", nums)

	addLost(nums)
	fmt.Println("addLost の後:", nums)

	nums = add(nums)
	fmt.Println("add の後:", nums)
}

// #endregion
