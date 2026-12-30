package main

import "fmt"

type Mapper interface {
	Map[U any](convert func(int) U) []U
}

func main() {
	var m Mapper
	fmt.Println(m)
}
