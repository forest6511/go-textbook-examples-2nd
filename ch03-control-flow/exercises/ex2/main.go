package main

import "fmt"

func main() {
	temps := []int{-5, -2, -8}
	highest := temps[0]
	for _, t := range temps {
		if t > highest {
			highest = t
		}
	}
	fmt.Println("最高気温:", highest)
}
