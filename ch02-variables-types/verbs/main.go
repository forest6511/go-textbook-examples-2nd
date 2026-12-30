package main

import "fmt"

func main() {
	n, s := 42, "42"
	fmt.Println(n, s) // 見分けがつかない
	fmt.Printf("%v %T\n", n, n)
	fmt.Printf("%v %T %q\n", s, s, s)
}
