package main

import "fmt"

func main() {
	var v any = 10
	s := v.(string)
	fmt.Println(s)
}
