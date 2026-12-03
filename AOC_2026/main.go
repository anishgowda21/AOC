package main

import (
	"aoc_2026/d1"
	"aoc_2026/d2"
	"aoc_2026/d3"
	"fmt"
	"os"
	"strconv"
)

type solver func(string) int

var days = map[int][2]solver{
	1: {d1.Part1, d1.Part2},
	2: {d2.Part1, d2.Part2},
	3: {d3.Part1, d3.Part2},
}

func main() {
	if len(os.Args) < 2 || len(os.Args) > 3 {
		fmt.Println("usage: go run . <day> [part]")
		os.Exit(1)
	}

	day, err := strconv.Atoi(os.Args[1])
	if err != nil {
		fmt.Println("error: day must be a number")
		os.Exit(1)
	}

	parts, ok := days[day]
	if !ok {
		fmt.Printf("error: day %d not registered in main.go\n", day)
		os.Exit(1)
	}

	part := 0
	if len(os.Args) == 3 {
		part, err = strconv.Atoi(os.Args[2])
		if err != nil || part < 1 || part > 2 {
			fmt.Println("error: part must be 1 or 2")
			os.Exit(1)
		}
	}

	file := fmt.Sprintf("d%d/puzzle.txt", day)

	for p := 1; p <= 2; p++ {
		if part == 0 || part == p {
			fmt.Printf("d%dp%d: %d\n", day, p, parts[p-1](file))
		}
	}
}
