package main

import "fmt"

func main() {
	price1, count1 := 1200, 2
	total1 := price1 * count1
	if total1 < 3000 {
		total1 += 500 // 送料
	}
	fmt.Println(total1)

	price2, count2 := 800, 5
	total2 := price2 * count2
	if total2 < 3000 {
		total2 += 500 // 送料
	}
	fmt.Println(total2)
}
