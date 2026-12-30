package main

import "fmt"

func main() {
	a, b := 0.1, 0.2
	sum := a + b
	fmt.Println(sum)
	fmt.Println(sum == 0.3)
	fmt.Printf("%.2f\n", sum) // 小数点以下2桁で表示する
}
