package main

import "fmt"

func contains(list []any, target any) bool {
	for _, v := range list {
		if v == target {
			return true
		}
	}
	return false
}

func main() {
	fmt.Println(contains([]any{1, 2, 3}, 2))
	fmt.Println(contains([]any{1, 2, 3}, "2")) // 型の間違い
}
