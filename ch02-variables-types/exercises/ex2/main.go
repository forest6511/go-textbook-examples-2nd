package main

import "fmt"

func main() {
	done, total := 3, 8
	rate := float64(done) / float64(total) * 100
	fmt.Println("進み具合:", rate, "%")
}
