package main

import "fmt"

func main() {
	for i := range 5 {
		if i == 1 {
			continue
		}
		if i == 3 {
			break
		}
		fmt.Println(i)
	}
}
