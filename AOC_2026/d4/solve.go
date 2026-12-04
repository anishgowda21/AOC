package d4

import (
	"aoc_2026/util"
	"strings"
)

func Part1(file string) int {
	lines := util.ReadLines(file)
	cost := 0
	for _, line := range lines {

	outer:
		for k := 1; k <= len(line); k++ {
			for c := 0; c <= k-1; c++ {
				var seen byte = 0
				for i := c; i < len(line); i += k {
					if line[i] == '?' {
						continue
					}

					if seen == 0 {
						seen = line[i]
						continue
					}

					if line[i] != seen {
						continue outer
					}

				}
			}
			cost += k
			break outer
		}
	}
	return cost
}

func Part2(file string) int {
	lines := util.ReadLines(file)
	var sb strings.Builder

	for _, line := range lines {
		sb.WriteString(line)
	}

	fin := sb.String()
outer:
	for k := 1; k <= len(fin); k++ {
		for c := 0; c <= k-1; c++ {
			var seen byte = 0
			for i := c; i < len(fin); i += k {
				if fin[i] == '?' {
					continue
				}

				if seen == 0 {
					seen = fin[i]
					continue
				}

				if fin[i] != seen {
					continue outer
				}
			}
		}
		return k
	}
	return -1
}
