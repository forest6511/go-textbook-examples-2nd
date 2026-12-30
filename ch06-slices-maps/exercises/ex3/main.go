package main

import "fmt"

func unique(names []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, name := range names {
		if seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, name)
	}
	return out
}

func main() {
	names := []string{"Bob", "Alice", "Bob", "Carol", "Alice"}
	fmt.Println(unique(names))
}
