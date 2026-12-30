package main

import "fmt"

type Duration struct {
	Minutes int
}

func (d Duration) String() string {
	return fmt.Sprintf("%d時間%02d分", d.Minutes/60, d.Minutes%60)
}

func main() {
	fmt.Println(Duration{Minutes: 95})
	fmt.Println(Duration{Minutes: 60})
}
