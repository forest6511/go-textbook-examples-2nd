package main

import "fmt"

func main() {
	stock := map[string]int{
		"りんご": 3,
		"みかん": 0,
	}

	stock["ぶどう"] = 5 // 追加
	stock["りんご"] = 2 // 更新
	fmt.Println("りんご:", stock["りんご"])
	fmt.Println("種類の数:", len(stock))

	delete(stock, "ぶどう")
	fmt.Println("種類の数:", len(stock))
}
