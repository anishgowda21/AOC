package d8

import (
	"aoc_2026/util"
	"fmt"
	"strconv"
	"strings"
)

func con(s string) int {
	i, _ := strconv.Atoi(s)
	return i
}

func reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func stepOf(p, seedLen int) int {
	lo, hi := 1, 1<<27

	for lo < hi {
		mid := (lo + hi) / 2

		if (seedLen + mid*(mid+1)/2) >= p {
			hi = mid
		} else {
			lo = mid + 1
		}
	}

	return lo
}

func Part1(file string) int {
	lines := util.ReadLines(file)
	_, seed, _ := strings.Cut(lines[0], " ")
	_, sStart, _ := strings.Cut(lines[1], ": ")
	_, sLen, _ := strings.Cut(lines[2], ": ")

	start, targetLen := con(sStart), con(sLen)

	step := 0
	password := seed
	for {
		part := reverse(password[step : step*2+1])
		password += part
		step++
		if len(password) > (start + targetLen + 10) {
			break
		}

	}
	fmt.Println(password[start-1 : start+targetLen-1])
	return 0
}

func Part2(file string) int {
	lines := util.ReadLines(file)
	_, seed, _ := strings.Cut(lines[0], " ")
	_, sStart, _ := strings.Cut(lines[1], ": ")
	_, sLen, _ := strings.Cut(lines[2], ": ")

	start, targetLen := 100_000_000_000_000+con(sStart), con(sLen)
	var res strings.Builder
	for p := start; p < start+targetLen; p++ {
		q := p
		for q > len(seed) {
			n := stepOf(q, len(seed))
			k := q - (len(seed) + (n-1)*n/2)
			q = 2*n - k
		}
		res.WriteByte(seed[q-1])
	}

	fmt.Println(res.String())
	return 0
}
