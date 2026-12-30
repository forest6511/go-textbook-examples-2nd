package main

import "fmt"

func main() {
	var stock map[string]int // 宣言しただけのマップは nil
	fmt.Println("読み取り:", stock["りんご"])

	stock["りんご"] = 3 // ここで panic になる
}
