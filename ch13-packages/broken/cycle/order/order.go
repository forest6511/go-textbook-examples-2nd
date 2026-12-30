package order

import (
	"fmt"

	"example.com/hello/customer"
)

type Order struct{ Total int }

func Print() {
	fmt.Println(customer.Discount(Order{Total: 1000}))
}
