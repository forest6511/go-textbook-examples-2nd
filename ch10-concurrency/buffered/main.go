package main

import "fmt"

func main() {
	ch := make(chan string, 2)
	ch <- "A"
	ch <- "B"
	fmt.Println(len(ch), cap(ch))
	fmt.Println(<-ch, <-ch)
}
