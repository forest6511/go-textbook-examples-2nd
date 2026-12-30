package main

import "fmt"

func main() {
	fruits := []string{"りんご", "みかん", "ぶどう"}
	fmt.Println(fruits[0], len(fruits))

	for i, fruit := range fruits {
		fmt.Println(i, fruit)
	}

	total := 0
	for _, price := range []int{120, 80, 300} { // 添字は使わない
		total += price
	}
	fmt.Println("合計:", total)
}
