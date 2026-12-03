package d1

import (
	"aoc_2026/util"
	"cmp"
	"maps"
	"slices"
)

func Part1(file string) int {
	nums := util.ReadInt(file)

	m := make(map[int]int)

	for _, n := range nums {
		m[n] += 1
	}

	keys := slices.SortedFunc(maps.Keys(m), func(a, b int) int {
		return cmp.Compare(m[b], m[a])
	})

	res := 1

	for _, k := range keys[:3] {
		res *= k
	}

	return res
}

func Part2(file string) int {
	nums := util.ReadInt(file)

	m := make(map[int]int)

	for _, n := range nums {
		m[n] += 1
	}

	keys := slices.SortedFunc(maps.Keys(m), func(a, b int) int {
		return cmp.Compare(m[a], m[b])
	})

	res := 1

	for _, k := range keys[:3] {
		res *= k
	}

	return res
}
