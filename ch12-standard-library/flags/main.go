package main

import (
	"flag"
	"fmt"
)

func main() {
	name := flag.String("name", "ゲスト", "呼びかける名前")
	count := flag.Int("n", 1, "繰り返す回数")
	flag.Parse()

	for range *count {
		fmt.Println("こんにちは、" + *name + "さん")
	}
	fmt.Println("残り:", flag.Args())
}
