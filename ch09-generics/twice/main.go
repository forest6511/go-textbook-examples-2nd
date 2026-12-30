package main

import "fmt"

func containsInt(list []int, target int) bool {
	for _, v := range list {
		if v == target {
			return true
		}
	}
	return false
}

func containsString(list []string, target string) bool {
	for _, v := range list {
		if v == target {
			return true
		}
	}
	return false
}

func main() {
	fmt.Println(containsInt([]int{1, 2, 3}, 2))
	fmt.Println(containsString([]string{"go", "web"}, "db"))
}
