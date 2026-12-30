package main

import (
	"fmt"
	"uuid"
)

func main() {
	fmt.Println(uuid.New())
	fmt.Println(uuid.New())
	_, err := uuid.Parse("abc")
	fmt.Println(err)
}
