package main

import "fmt"

func main() {
	done, total := 3, 8
	rate := done / total * 100
	fmt.Println("進み具合:", rate, "%")
}
