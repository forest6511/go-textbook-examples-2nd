package main

import "fmt"

func divmod(a, b int) (int, int) {
	return a / b, a % b
}

func main() {
	q, r := divmod(17, 5)
	fmt.Println("商:", q, "余り:", r)

	_, r = divmod(20, 6) // 商は使わない
	fmt.Println("余り:", r)
}
