package main

import "fmt"

func convert[T, U any](list []T, f func(T) U) []U {
	result := make([]U, 0, len(list))
	for _, v := range list {
		result = append(result, f(v))
	}
	return result
}

func main() {
	words := []string{"go", "web", "sqlite"}
	fmt.Println(convert(words, func(s string) int { return len(s) }))
}
