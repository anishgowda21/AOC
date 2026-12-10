package util

import (
	"os"
	"strconv"
	"strings"
)

func ReadLines(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return strings.Split(strings.TrimSpace(string(data)), "\n")
}

func ReadFile(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return strings.TrimSpace(string(data))
}

func toInts(lines []string) []int {
	nums := make([]int, 0, len(lines))
	for _, l := range lines {
		n, err := strconv.Atoi(strings.TrimSpace(l))
		if err != nil {
			panic(err)
		}
		nums = append(nums, n)
	}
	return nums
}

func ReadInt(path string) []int {
	return toInts(ReadLines(path))
}
