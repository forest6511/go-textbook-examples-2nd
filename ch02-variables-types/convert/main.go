package main

import "fmt"

func main() {
	price := 980
	rate := 1.1
	total := float64(price) * rate
	fmt.Println(total)
	fmt.Println(int(9.99 * rate)) // 小数点以下は切り捨て
}
