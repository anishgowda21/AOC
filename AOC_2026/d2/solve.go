package d2

import (
	"os"
	"strings"
)

func Part1(file string) int {
	dataBytes, _ := os.ReadFile(file)
	data := strings.TrimSpace(string(dataBytes))

	total := 0
	curr := 0
	for _, c := range data {
		target := strings.IndexRune("roygbv", c)
		if target < 0 {
			continue
		}
		dist := (target - curr + 6) % 6
		if dist == 0 {
			dist = 6
		}

		total += dist
		curr = target
	}

	return total

}

func Part2(file string) int {
	dataBytes, _ := os.ReadFile(file)
	data := strings.TrimSpace(string(dataBytes))

	m := make(map[rune]int)

	for _, c := range data {
		m[c] += 1
	}

	var sb strings.Builder
	for _, c := range "rvbgyo" {
		for range m[c] {
			sb.WriteRune(c)
		}
	}
	total := 0
	curr := 0
	for _, c := range sb.String() {
		target := strings.IndexRune("roygbv", c)
		if target < 0 {
			continue
		}
		dist := (target - curr + 6) % 6
		if dist == 0 {
			dist = 6
		}

		total += dist
		curr = target
	}

	return total

}
