package main

import "fmt"

func main() {
	price := 980
	p := &price     // price のアドレスを入れる
	fmt.Println(*p) // アドレスの先の値を読む

	*p = 500 // アドレスの先の値を変える
	fmt.Println(price)
	fmt.Printf("%T\n", p)
}
