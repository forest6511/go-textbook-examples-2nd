package main

import "fmt"

func main() {
	for n := 2; n <= 20; n++ {
		prime := true
		for d := 2; d < n; d++ {
			if n%d == 0 {
				prime = false
				break
			}
		}
		if prime {
			fmt.Print(n, " ")
		}
	}
	fmt.Println()
}
