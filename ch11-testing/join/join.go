package join

import "strings"

func Plus(words []string) string {
	s := ""
	for _, w := range words {
		s += w
	}
	return s
}

func Builder(words []string) string {
	var b strings.Builder
	for _, w := range words {
		b.WriteString(w)
	}
	return b.String()
}
