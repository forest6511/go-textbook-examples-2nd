package main

import "fmt"

func main() {
	total, count := 100, 0
	if count > 0 && total/count > 10 {
		fmt.Println("平均は10より大きい")
	} else {
		fmt.Println("計算しない")
	}
}
