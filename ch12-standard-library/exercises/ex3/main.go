package main

import (
	"fmt"
	"time"
)

func daysUntil(from, to string) (int, error) {
	a, err := time.Parse(time.DateOnly, from)
	if err != nil {
		return 0, err
	}
	b, err := time.Parse(time.DateOnly, to)
	if err != nil {
		return 0, err
	}
	return int(b.Sub(a).Hours() / 24), nil
}

func main() {
	fmt.Println(daysUntil("2027-01-05", "2027-03-01"))
	fmt.Println(daysUntil("2027-01-05", "3月1日"))
}
