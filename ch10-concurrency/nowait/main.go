package main

import (
	"fmt"
	"time"
)

func fetch(name string) {
	time.Sleep(300 * time.Millisecond)
	fmt.Println(name + ": OK")
}

func main() {
	for _, name := range []string{"A", "B", "C"} {
		go fetch(name)
	}
	fmt.Println("mainの終わり")
}
