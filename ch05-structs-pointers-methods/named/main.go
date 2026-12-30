package main

import "fmt"

type Yen int

func (y Yen) WithTax() Yen {
	return y + y/10
}

func main() {
	price := Yen(980)
	fmt.Println(price, price.WithTax())
}
