package main

import "fmt"

func main() {
	// 回数で繰り返す
	for i := 0; i < 3; i++ {
		fmt.Print(i, " ")
	}
	fmt.Println()

	// 条件を満たす間、繰り返す
	n := 100
	for n > 10 {
		n /= 2
	}
	fmt.Println(n)

	// 抜けるまで繰り返す
	count := 0
	for {
		count++
		if count == 5 {
			break
		}
	}
	fmt.Println(count)
}
