package main

import "fmt"

func describe(v any) string {
	switch x := v.(type) {
	case int:
		return fmt.Sprintf("整数 %d、2倍は %d", x, x*2)
	case string:
		return fmt.Sprintf("文字列 %q、%dバイト", x, len(x))
	case nil:
		return "値がありません"
	default:
		return fmt.Sprintf("扱わない型 %T", x)
	}
}

func main() {
	fmt.Println(describe(21))
	fmt.Println(describe("Go"))
	fmt.Println(describe(nil))
	fmt.Println(describe(1.5))
}
