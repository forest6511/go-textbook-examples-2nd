package main

import "fmt"

type Point struct {
	X, Y int
}

func (p Point) MoveValue(dx int)    { p.X += dx }
func (p *Point) MovePointer(dx int) { p.X += dx }

func main() {
	a := Point{X: 1, Y: 2}
	b := a
	p := &a

	a.MoveValue(10)
	p.MovePointer(5)
	fmt.Println(a, b, *p)
}
