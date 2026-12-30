package main

import "fmt"

func main() {
	day := "土"
	switch day {
	case "土", "日":
		fmt.Println("休み")
	case "水":
		fmt.Println("午前だけ")
	default:
		fmt.Println("営業日")
	}
}
