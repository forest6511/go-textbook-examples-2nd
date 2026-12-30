package main

import (
	"fmt"
	"runtime"
	"time"
)

// first は、先に届いた方だけを返す
func first(ch chan string) string {
	go func() { ch <- "A" }()
	go func() { ch <- "B" }()
	return <-ch
}

func main() {
	first(make(chan string, 2))
	time.Sleep(100 * time.Millisecond)
	fmt.Println("バッファあり:", runtime.NumGoroutine())

	first(make(chan string))
	time.Sleep(100 * time.Millisecond)
	fmt.Println("バッファなし:", runtime.NumGoroutine())
}
