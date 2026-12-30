package main

import (
	"testing"

	"github.com/gobwas/glob"
)

func TestPointAt(t *testing.T) {
	for _, test := range []struct {
		name    string
		pattern string
		offset  int
		want    string
	}{
		{"single line", "é[", len("é["), "é[\n--^ error\n\n"},
		{"middle line", "src/\n[a-cx]\nlast", len("src/\n[a-cx"), "src/\n[a-cx]\n-----^ error\nlast\n\n"},
		{"before newline", "[c-a]\nnext", len("[c-a]"), "[c-a]\n-----^ error\nnext\n\n"},
		{"tab after text", "abc\t[", len("abc\t["), "abc\t[\n---\t-^ error\n\n"},
		{"tab and UTF-8", "pré\r\n\tΩ[", len("pré\r\n\tΩ["), "pré\r\n\tΩ[\n\t--^ error\n\n"},
		{"empty last line", "[abc\n", len("[abc\n"), "[abc\n\n^ error\n\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := &glob.SyntaxError{Offset: test.offset, Reason: "error"}
			if got := pointAt(test.pattern, err); got != test.want {
				t.Errorf("pointAt(%q, %v) = %q, want %q", test.pattern, err, got, test.want)
			}
		})
	}
}
