package main

import "fmt"

func main() {
	stock := map[string]int{"りんご": 3, "みかん": 0}

	// 値だけを受け取ると、どちらも 0 になる
	fmt.Println(stock["みかん"], stock["バナナ"])

	for _, name := range []string{"みかん", "バナナ"} {
		if n, ok := stock[name]; ok {
			fmt.Println(name, "の在庫は", n)
		} else {
			fmt.Println(name, "は扱っていない")
		}
	}
}
