package main

import "fmt"

const taxRate = 0.1

func main() {
	price := 980.0
	fmt.Println(price * taxRate)

	a, b := 0.1, 0.2
	fmt.Println(a+b, 0.1+0.2) // 変数どうしと、定数どうし
}
