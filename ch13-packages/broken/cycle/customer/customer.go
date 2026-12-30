package customer

import "example.com/hello/order"

func Discount(o order.Order) int {
	return o.Total / 10
}
