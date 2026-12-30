package join

import (
	"slices"
	"testing"
)

var words = slices.Repeat([]string{"go"}, 1000)

func BenchmarkPlus(b *testing.B) {
	for b.Loop() {
		Plus(words)
	}
}

func BenchmarkBuilder(b *testing.B) {
	for b.Loop() {
		Builder(words)
	}
}
