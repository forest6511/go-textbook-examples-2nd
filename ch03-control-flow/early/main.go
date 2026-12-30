package main

import "fmt"

func main() {
	stock, order := 5, 3

	if order <= 0 {
		fmt.Println("数量は1以上にしてください")
		return
	}
	if order > stock {
		fmt.Println("在庫が足りません")
		return
	}
	fmt.Println("注文を受け付けました。残り:", stock-order)
}
