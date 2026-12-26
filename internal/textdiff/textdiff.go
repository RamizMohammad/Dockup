// Package textdiff compares two texts line by line (Myers' algorithm) and
// groups the result into unified-diff hunks.
package textdiff

import "strings"

// Line is one line of a hunk: Op is ' ' (same), '-' (only in the old text)
// or '+' (only in the new text).
type Line struct {
	Op   string `json:"t"`
	Text string `json:"s"`
}

// Hunk is a run of changes with context lines around them, numbered as in
// a unified diff (1-based).
type Hunk struct {
	OldStart int    `json:"oldStart"`
	OldLines int    `json:"oldLines"`
	NewStart int    `json:"newStart"`
	NewLines int    `json:"newLines"`
	Lines    []Line `json:"lines"`
}

// Result is the comparison of two texts.
type Result struct {
	Same    bool   `json:"same"`
	Added   int    `json:"added"`
	Removed int    `json:"removed"`
	Hunks   []Hunk `json:"hunks"`
	TooBig  bool   `json:"tooBig,omitempty"` // too different to compare line by line
}

// MaxEdits bounds the work: texts that differ in more lines than this are
// reported as TooBig.
const MaxEdits = 2000

// Split cuts a text into lines, without a trailing empty line.
func Split(s string) []string {
	if s == "" {
		return nil
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	l := strings.Split(s, "\n")
	if l[len(l)-1] == "" {
		l = l[:len(l)-1]
	}
	return l
}

// Diff compares old and new, with ctx lines of context around changes.
func Diff(old, new string, ctx int) Result {
	a, b := Split(old), Split(new)
	ops, ok := edits(a, b)
	if !ok {
		return Result{TooBig: true, Added: len(b), Removed: len(a)}
	}
	r := Result{Hunks: []Hunk{}}
	for _, o := range ops {
		switch o {
		case '+':
			r.Added++
		case '-':
			r.Removed++
		}
	}
	r.Same = r.Added == 0 && r.Removed == 0
	if r.Same {
		return r
	}
	// walk the script, keeping line numbers, and cut it into hunks
	type row struct {
		op   byte
		text string
		ai   int // 0-based index in a (for ' ' and '-')
		bi   int // 0-based index in b (for ' ' and '+')
	}
	rows := make([]row, 0, len(ops))
	i, j := 0, 0
	for _, o := range ops {
		switch o {
		case ' ':
			rows = append(rows, row{' ', a[i], i, j})
			i++
			j++
		case '-':
			rows = append(rows, row{'-', a[i], i, j})
			i++
		case '+':
			rows = append(rows, row{'+', b[j], i, j})
			j++
		}
	}
	for k := 0; k < len(rows); {
		if rows[k].op == ' ' {
			k++
			continue
		}
		start := max(k-ctx, 0)
		end := k
		// extend while the next change is within 2*ctx same lines
		for end < len(rows) {
			if rows[end].op != ' ' {
				end++
				continue
			}
			run := end
			for run < len(rows) && rows[run].op == ' ' {
				run++
			}
			if run < len(rows) && run-end <= 2*ctx {
				end = run
				continue
			}
			end = min(end+ctx, len(rows))
			break
		}
		hk := Hunk{OldStart: rows[start].ai + 1, NewStart: rows[start].bi + 1}
		for _, x := range rows[start:end] {
			hk.Lines = append(hk.Lines, Line{Op: string(x.op), Text: x.text})
			if x.op != '+' {
				hk.OldLines++
			}
			if x.op != '-' {
				hk.NewLines++
			}
		}
		// an empty side starts at the line before it, as in unified diffs
		if hk.OldLines == 0 {
			hk.OldStart--
		}
		if hk.NewLines == 0 {
			hk.NewStart--
		}
		r.Hunks = append(r.Hunks, hk)
		k = end
	}
	return r
}

// edits returns the shortest edit script from a to b as ' ', '-' and '+'
// operations, or false when it needs more than MaxEdits edits.
func edits(a, b []string) ([]byte, bool) {
	n, m := len(a), len(b)
	mx := n + m
	if mx == 0 {
		return nil, true
	}
	limit := min(mx, MaxEdits)
	off := limit + 1
	v := make([]int, 2*limit+3)
	var trace [][]int
	for d := 0; d <= limit; d++ {
		// keep the diagonals the backtrack reads: k from -d-1 to d+1
		snap := make([]int, 2*d+3)
		copy(snap, v[off-d-1:off+d+2])
		trace = append(trace, snap)
		for k := -d; k <= d; k += 2 {
			var x int
			if k == -d || (k != d && v[off+k-1] < v[off+k+1]) {
				x = v[off+k+1]
			} else {
				x = v[off+k-1] + 1
			}
			y := x - k
			for x < n && y < m && a[x] == b[y] {
				x++
				y++
			}
			v[off+k] = x
			if x >= n && y >= m {
				return backtrack(trace, d, n, m), true
			}
		}
	}
	return nil, false
}

func backtrack(trace [][]int, d, n, m int) []byte {
	var out []byte
	x, y := n, m
	for ; d > 0; d-- {
		v, o := trace[d], d+1 // v[o+k] is diagonal k after round d-1
		k := x - y
		var pk int
		if k == -d || (k != d && v[o+k-1] < v[o+k+1]) {
			pk = k + 1
		} else {
			pk = k - 1
		}
		px := v[o+pk]
		py := px - pk
		for x > px && y > py {
			out = append(out, ' ')
			x--
			y--
		}
		if x == px {
			out = append(out, '+')
		} else {
			out = append(out, '-')
		}
		x, y = px, py
	}
	for x > 0 && y > 0 {
		out = append(out, ' ')
		x--
		y--
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}
