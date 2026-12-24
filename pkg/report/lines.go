package report

import "strings"

const (
	contextLines = 3
	// maxDiffCells bounds the line diff table; larger edits are shown as a
	// full removal and addition.
	maxDiffCells = 1_000_000
)

// line is one row of a line diff. Op is "add", "remove", "same" or "skip".
type line struct {
	Op   string
	Sign string
	Text string
}

// diffLines compares two texts line by line, keeping a few unchanged lines
// around each change.
func diffLines(from, to string) []line {
	a, b := strings.Split(from, "\n"), strings.Split(to, "\n")
	pre := 0
	for pre < len(a) && pre < len(b) && a[pre] == b[pre] {
		pre++
	}
	post := 0
	for post < len(a)-pre && post < len(b)-pre && a[len(a)-1-post] == b[len(b)-1-post] {
		post++
	}

	var out []line
	same := func(texts []string) {
		for _, t := range texts {
			out = append(out, line{"same", " ", t})
		}
	}
	same(a[:pre])
	out = append(out, diffMiddle(a[pre:len(a)-post], b[pre:len(b)-post])...)
	same(a[len(a)-post:])
	return collapse(out)
}

// diffMiddle is a longest-common-subsequence diff.
func diffMiddle(a, b []string) []line {
	var out []line
	i, j := 0, 0
	if len(a)*len(b) <= maxDiffCells {
		lcs := make([][]int32, len(a)+1)
		for i := range lcs {
			lcs[i] = make([]int32, len(b)+1)
		}
		for i := len(a) - 1; i >= 0; i-- {
			for j := len(b) - 1; j >= 0; j-- {
				if a[i] == b[j] {
					lcs[i][j] = lcs[i+1][j+1] + 1
				} else {
					lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
				}
			}
		}
		for i < len(a) && j < len(b) {
			switch {
			case a[i] == b[j]:
				out = append(out, line{"same", " ", a[i]})
				i++
				j++
			case lcs[i+1][j] >= lcs[i][j+1]:
				out = append(out, line{"remove", "-", a[i]})
				i++
			default:
				out = append(out, line{"add", "+", b[j]})
				j++
			}
		}
	}
	for ; i < len(a); i++ {
		out = append(out, line{"remove", "-", a[i]})
	}
	for ; j < len(b); j++ {
		out = append(out, line{"add", "+", b[j]})
	}
	return out
}

// collapse replaces unchanged lines far from any change with a marker.
func collapse(lines []line) []line {
	keep := make([]bool, len(lines))
	for i, l := range lines {
		if l.Op == "same" {
			continue
		}
		for k := max(0, i-contextLines); k <= min(len(lines)-1, i+contextLines); k++ {
			keep[k] = true
		}
	}
	var out []line
	for i, l := range lines {
		if keep[i] {
			out = append(out, l)
		} else if i == 0 || keep[i-1] {
			out = append(out, line{"skip", " ", "⋯"})
		}
	}
	return out
}
