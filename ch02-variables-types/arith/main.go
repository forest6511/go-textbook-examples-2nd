package main

import "fmt"

func main() {
	fmt.Println(7/2, 7%2)
	fmt.Println(-7/2, -7%2)
	fmt.Println(7.0 / 2)

	n := 10
	n += 5 // n = n + 5 と同じ
	n++    // 1 増やす
	fmt.Println(n)
}
