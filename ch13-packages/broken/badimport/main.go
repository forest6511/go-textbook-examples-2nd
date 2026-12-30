package main

import (
	"fmt"

	"hello/price"
)

func main() {
	fmt.Println(price.WithTax(980))
}
