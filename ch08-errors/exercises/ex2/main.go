package main

import (
	"fmt"
	"strconv"
)

func parseAge(s string) (int, error) {
	age, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("年齢 %q を読む: %w", s, err)
	}
	if age < 0 || age > 150 {
		return 0, fmt.Errorf("年齢 %d は範囲外です", age)
	}
	return age, nil
}

func main() {
	for _, s := range []string{"30", "三十", "200"} {
		age, err := parseAge(s)
		if err != nil {
			fmt.Println("エラー:", err)
			continue
		}
		fmt.Println(age)
	}
}
