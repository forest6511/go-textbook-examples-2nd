package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func writeReport(w io.Writer, total int) {
	fmt.Fprintf(w, "合計: %d円\n", total)
}

func main() {
	writeReport(os.Stdout, 1500)

	var sb strings.Builder
	writeReport(&sb, 1500)
	fmt.Printf("%q\n", sb.String())
}
