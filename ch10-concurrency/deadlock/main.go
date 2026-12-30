package main

import "fmt"

func main() {
	ch := make(chan string)
	ch <- "A" // 受け取る相手がいない
	fmt.Println(<-ch)
}
