package main

import "fmt"

func orderTotal(price, count int) int {
	total := price * count
	if total < 3000 {
		total += 500 // 送料
	}
	return total
}

func main() {
	fmt.Println(orderTotal(1200, 2))
	fmt.Println(orderTotal(800, 5))
}
