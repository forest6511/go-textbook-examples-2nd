package main

import "fmt"

// send は送るだけ。受け取ろうとするとコンパイルエラーになる
func send(ch chan<- int, n int) {
	defer close(ch)
	for i := range n {
		ch <- i * 10
	}
}

// sum は受け取るだけ
func sum(ch <-chan int) int {
	total := 0
	for v := range ch {
		total += v
	}
	return total
}

func main() {
	ch := make(chan int)
	go send(ch, 4)
	fmt.Println(sum(ch))
}
