package main

import "fmt"

func sign(n int) string {
	if n >= 0 {
		return "0以上"
	}
}

func main() {
	fmt.Println(sign(3))
}
