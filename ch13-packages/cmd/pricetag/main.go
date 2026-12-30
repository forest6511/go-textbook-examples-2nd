package main

import (
	"fmt"

	"example.com/bm/price"
)

func main() {
	fmt.Println(price.WithTax(980))
}
