package textdiff

import (
	"strings"
	"testing"
)

// apply rebuilds the new text from the old one and the hunks.
func apply(old string, r Result) string {
	a := Split(old)
	var out []string
	pos := 0
	for _, h := range r.Hunks {
		start := h.OldStart - 1
		if h.OldLines == 0 {
			start = h.OldStart
		}
		out = append(out, a[pos:start]...)
		pos = start
		for _, l := range h.Lines {
			switch l.Op {
			case " ":
				out = append(out, l.Text)
				pos++
			case "-":
				pos++
			case "+":
				out = append(out, l.Text)
			}
		}
	}
	out = append(out, a[pos:]...)
	return strings.Join(out, "\n")
}

func TestDiff(t *testing.T) {
	cases := [][2]string{
		{"", ""},
		{"a\nb\nc\n", "a\nb\nc\n"},
		{"", "a\nb\n"},
		{"a\nb\n", ""},
		{"a\nb\nc\nd\ne\nf\ng\nh\ni\nj\nk\nl\n", "a\nb\nX\nd\ne\nf\ng\nh\ni\nj\nY\nl\nm\n"},
		{"services:\n  web:\n    image: nginx:1.25\n    ports:\n      - 80:80\n", "services:\n  web:\n    image: nginx:1.27\n    ports:\n      - 8080:80\n  db:\n    image: postgres:16\n"},
		{"x\ny\nz", "z\ny\nx"},
	}
	for _, c := range cases {
		r := Diff(c[0], c[1], 3)
		if r.TooBig {
			t.Fatalf("too big: %q", c)
		}
		want := strings.Join(Split(c[1]), "\n")
		if got := apply(c[0], r); got != want {
			t.Errorf("apply(%q) = %q, want %q (%+v)", c[0], got, want, r)
		}
		if r.Same != (strings.Join(Split(c[0]), "\n") == want) {
			t.Errorf("same wrong for %q", c)
		}
	}
	r := Diff("a\nb\nc\nd\ne\nf\ng\nh\ni\nj\nk\nl\n", "a\nb\nX\nd\ne\nf\ng\nh\ni\nj\nY\nl\n", 1)
	if len(r.Hunks) != 2 || r.Added != 2 || r.Removed != 2 {
		t.Fatalf("hunks %+v", r)
	}
	if h := r.Hunks[0]; h.OldStart != 2 || h.OldLines != 3 || h.NewStart != 2 || h.NewLines != 3 {
		t.Errorf("first hunk %+v", h)
	}
}

func TestTooBig(t *testing.T) {
	var a, b []string
	for i := 0; i < MaxEdits; i++ {
		a = append(a, "a"+string(rune('0'+i%10)))
		b = append(b, "b"+string(rune('0'+i%10)))
	}
	if r := Diff(strings.Join(a, "\n"), strings.Join(b, "\n"), 3); !r.TooBig {
		t.Fatal("want too big")
	}
}
