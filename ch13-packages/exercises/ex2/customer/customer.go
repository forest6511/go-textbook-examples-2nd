package customer

import "example.com/bm/exercises/ex2/order"

func Discount(o order.Order) int {
	return o.Total / 10
}
