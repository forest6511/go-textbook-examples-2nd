package main

import "fmt"

func main() {
	for _, n := range []int{3, -1, 5, 0, 8} {
		if n < 0 {
			continue // この回だけ飛ばす
		}
		if n == 0 {
			break // 繰り返しを終える
		}
		fmt.Println(n)
	}
}
