package main
import "testing"

func joinConcat(items []string, sep string) string {
	var s string
	for i, item := range items {
		if i > 0 {
			s += sep
		}
		s += item
	}
	return s
}

func BenchmarkJoin(b *testing.B) {
	items := make([]string, 10000)
	for i := range items {
		items[i] = "word"
	}

	b.Run("builder", func(b *testing.B) {
		for b.Loop() {
			Join(items, ",")
		}
	})
	b.Run("concat", func(b *testing.B) {
		for b.Loop() {
			joinConcat(items, ",")
		}
	})
}