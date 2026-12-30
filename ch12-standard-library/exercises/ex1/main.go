package main

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

func count(r io.Reader) (map[string]int, error) {
	counts := map[string]int{}
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		for _, w := range strings.Fields(sc.Text()) {
			counts[strings.ToLower(w)]++
		}
	}
	return counts, sc.Err()
}

func main() {
	fmt.Println(count(strings.NewReader("Go is fun\ngo go")))
}
