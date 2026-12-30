package main

import "fmt"

type Rect struct {
	Width, Height int
}

func (r *Rect) Area() int {
	return r.Width * r.Height
}

func (r *Rect) Scale(n int) {
	r.Width *= n
	r.Height *= n
}

func main() {
	r := Rect{Width: 3, Height: 4}
	fmt.Println(r.Area())
	r.Scale(2)
	fmt.Println(r.Area())
}
