package main

import (
	"fmt"

	"example.com/bm/exercises/ex2/customer"
	"example.com/bm/exercises/ex2/order"
)

func main() {
	fmt.Println(customer.Discount(order.Order{Total: 1000}))
}
