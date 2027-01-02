package glob

import (
	"fmt"
	"strings"
	"testing"
)

func TestStarLiteralRetries(t *testing.T) {
	for _, tc := range []struct {
		pattern, input string
		want           bool
	}{
		{"*ab[0-9]", "ababab7", true}, {"*ab[0-9]", "abababx", false},
		{"*ab[0-9]", "ab/ab7", false}, {"*/ab[0-9]", "text/ab7", true},
		{"*界[0-9]", "界界界8", true}, {"*界[0-9]", "界/界8", false},
		{"*ab[0-9]", "/" + strings.Repeat("ab", 100) + "4", false},
		{"*ab[0-9]", strings.Repeat("ab", 100) + "4", true},
		{"*ab[0-9]", strings.Repeat("x", 400) + "ab4", true},
	} {
		if got := MustCompile(tc.pattern, '/').Match(tc.input); got != tc.want {
			t.Errorf("%s %s: %v", tc.pattern, tc.input, got)
		}
	}
}
func BenchmarkStarLiteralRetries(b *testing.B) {
	p := MustCompile("*ab[0-9]", '/')
	for _, n := range []int{64, 4096} {
		s := strings.Repeat("ab", n) + "x"
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if p.Match(s) {
					b.Fatal("unexpected match")
				}
			}
		})
	}
}
