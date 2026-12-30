package main

import (
	"errors"
	"fmt"
)

func average(total, count int) (float64, error) {
	if count == 0 {
		return 0, errors.New("件数が0です")
	}
	return float64(total) / float64(count), nil
}

func main() {
	avg, err := average(250, 4)
	if err != nil {
		fmt.Println("エラー:", err)
		return
	}
	fmt.Println("平均:", avg)

	_, err = average(250, 0)
	fmt.Println("エラー:", err)
}
