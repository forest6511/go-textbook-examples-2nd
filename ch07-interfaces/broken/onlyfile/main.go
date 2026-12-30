package main

import (
	"fmt"
	"os"
	"strings"
)

func writeReport(f *os.File, total int) {
	fmt.Fprintf(f, "合計: %d円\n", total)
}

func main() {
	writeReport(os.Stdout, 1500)

	var sb strings.Builder // 文字列を組み立てる型
	writeReport(&sb, 1500)
}
