package main

import (
	"fmt"
	"time"
)

func fetch(name string, wait time.Duration) string {
	time.Sleep(wait)
	return name + ": OK"
}

func main() {
	ch := make(chan string)
	go func() { ch <- fetch("A", 300*time.Millisecond) }()
	go func() { ch <- fetch("B", 100*time.Millisecond) }()

	fmt.Println(<-ch)
	fmt.Println(<-ch)
}
