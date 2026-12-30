package main

import (
	"fmt"
	"time"
)

func main() {
	start := time.Date(2027, 1, 5, 0, 30, 0, 0, time.UTC)
	end := start.Add(90 * time.Minute)
	fmt.Println(end.Sub(start))
	fmt.Println(start.AddDate(0, 1, 0).Format("2006-01-02"))

	tokyo, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(start.In(tokyo).Format("2006-01-02 15:04:05"))

	t, err := time.ParseInLocation(
		"2006-01-02 15:04", "2027-01-05 18:00", tokyo)
	fmt.Println(t, err)
	_, err = time.Parse("2006-01-02", "2027-13-01")
	fmt.Println(err)
}
