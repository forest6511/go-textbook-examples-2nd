package main

import (
	"fmt"
	"strings"
)

func main() {
	line := "  title=Go公式, tags=go web  "
	line = strings.TrimSpace(line)

	title, tags, found := strings.Cut(line, ", ")
	fmt.Printf("%q %q %t\n", title, tags, found)

	words := strings.Fields(strings.TrimPrefix(tags, "tags="))
	fmt.Printf("%q\n", words)
	fmt.Println(strings.Join(words, "/"))
	fmt.Println(strings.Split("a,b,,c", ","))
	fmt.Println(strings.ReplaceAll("2027/01/05", "/", "-"))
	fmt.Println(strings.Contains(title, "公式"))
}
