package main

import "fmt"

func main() {
	s := make([]int, 3, 5)
	fmt.Println("len:", len(s), "cap:", cap(s), s)

	for _, v := range []int{10, 20, 30} {
		s = append(s, v)
		fmt.Println("len:", len(s), "cap:", cap(s), s)
	}
}
