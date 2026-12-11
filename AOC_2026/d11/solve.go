package d11

import (
	"aoc_2026/util"
	"slices"
	"sort"
	"strconv"
	"strings"
)

type iv struct{ lo, hi int }

const inf = 1 << 60

func norm(s []iv) []iv {
	sort.Slice(s, func(i, j int) bool { return s[i].lo < s[j].lo })
	out := s[:0]
	for _, v := range s {
		if v.lo > v.hi {
			continue
		}
		if n := len(out); n > 0 && v.lo <= out[n-1].hi+1 {
			out[n-1].hi = max(out[n-1].hi, v.hi)
			continue
		}
		out = append(out, v)
	}
	return out
}

func clip(s []iv, lo, hi int) []iv {
	out := make([]iv, 0, len(s))
	for _, v := range s {
		if a, b := max(v.lo, lo), min(v.hi, hi); a <= b {
			out = append(out, iv{a, b})
		}
	}
	return out
}

func preOp(s []iv, parts []string) []iv {
	out := make([]iv, 0, len(s))
	if parts[2] == "acc" { // w = v + k  =>  v = w - k
		k := con(parts[4])
		for _, v := range s {
			out = append(out, iv{v.lo - k, v.hi - k})
		}
		return out
	}
	k := con(parts[2]) // w = k - v  =>  v = k - w
	for _, v := range s {
		out = append(out, iv{k - v.hi, k - v.lo})
	}
	return out
}

func pre(s []iv, parts []string) []iv {
	inv := preOp(s, parts)
	if len(parts) == 5 {
		return norm(inv)
	}
	y := con(parts[8])
	var t, f []iv
	if parts[7] == ">" { // true: v > y, false: v <= y
		t, f = clip(inv, y+1, inf), clip(s, -inf, y)
	} else { // true: v < y, false: v >= y
		t, f = clip(inv, -inf, y-1), clip(s, y, inf)
	}
	return norm(append(t, f...))
}

func con(s string) int {
	i, _ := strconv.Atoi(s)
	return i
}

func doOp(a, b int, op string) int {
	switch op {
	case "+":
		return a + b
	case "-":
		return a - b
	default:
		return 0
	}
}

func val(s string, acc int) int {
	if s == "acc" {
		return acc
	}
	return con(s)
}

func condTrue(parts []string, acc int) bool {
	p, q := val(parts[6], acc), val(parts[8], acc)
	switch parts[7] {
	case "<":
		return p < q
	case ">":
		return p > q
	}
	return false
}

func parse(line string, curr int) (int, bool) {
	parts := strings.Fields(line)
	a, b := val(parts[2], curr), val(parts[4], curr)
	op := parts[3]

	if len(parts) == 5 || condTrue(parts, curr) {
		return doOp(a, b, op), true
	}

	return 0, false
}

func Part1(file string) int {
	lines := util.ReadLines(file)
	cur := 2026
	for _, line := range lines {
		if new, ok := parse(line, cur); ok {
			cur = new
		}
	}

	return cur
}

func Part2(file string) int {
	lines := util.ReadLines(file)

	s := []iv{{2026, 2026}}
	for _, line := range slices.Backward(lines) {
		parts := strings.Fields(line)
		if len(parts) == 0 {
			continue
		}
		s = pre(s, parts)
	}

	total := 0
	for _, v := range s {
		total += v.hi - v.lo + 1
	}
	return total
}
