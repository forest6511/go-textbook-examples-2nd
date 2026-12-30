package main

import "fmt"

func addTax(price int) {
	price += price / 10
	fmt.Println("関数の中:", price)
}

func withTax(price int) int {
	return price + price/10
}

func main() {
	price := 1000
	addTax(price)
	fmt.Println("呼び出し元:", price)

	price = withTax(price)
	fmt.Println("戻り値を受け取る:", price)
}
