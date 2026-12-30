package main

import "fmt"

const (
	Low    = iota // 0
	Middle        // 1
	High          // 2
)

func main() {
	fmt.Println(Low, Middle, High)
}
