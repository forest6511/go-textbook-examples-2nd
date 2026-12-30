package main

import "fmt"

func main() {
	price, budget := 980, 1000
	fmt.Println(price <= budget)
	fmt.Println(price == budget, price != budget)

	canBuy := price <= budget
	fmt.Println("買える:", canBuy)
}
