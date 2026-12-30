package main

import "fmt"

type Yen int

func (y Yen) String() string {
	return fmt.Sprintf("%d円", int(y))
}

func main() {
	price := Yen(980)
	fmt.Println(price)
	fmt.Printf("税込 %v\n", price+price/10)
}
