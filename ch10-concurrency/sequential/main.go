package main

import (
	"fmt"
	"time"
)

// fetch は、応答に300ミリ秒かかる通信の代わり
func fetch(name string) string {
	time.Sleep(300 * time.Millisecond)
	return name + ": OK"
}

func main() {
	start := time.Now()
	for _, name := range []string{"A", "B", "C"} {
		fmt.Println(fetch(name))
	}
	fmt.Println(time.Since(start).Round(100 * time.Millisecond))
}
