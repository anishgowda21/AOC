package main

import (
	"aoc_2026/d1"
	"aoc_2026/d10"
	"aoc_2026/d11"
	"aoc_2026/d12"
	"aoc_2026/d2"
	"aoc_2026/d3"
	"aoc_2026/d4"
	"aoc_2026/d5"
	"aoc_2026/d6"
	"aoc_2026/d7"
	"aoc_2026/d8"
	"aoc_2026/d9"
	"flag"
	"fmt"
	"os"
)

type solver func(string) int

var days = map[int][2]solver{
	1:  {d1.Part1, d1.Part2},
	2:  {d2.Part1, d2.Part2},
	3:  {d3.Part1, d3.Part2},
	4:  {d4.Part1, d4.Part2},
	5:  {d5.Part1, d5.Part2},
	6:  {d6.Part1, d6.Part2},
	7:  {d7.Part1, d7.Part2},
	8:  {d8.Part1, d8.Part2},
	9:  {d9.Part1, d9.Part2},
	10: {d10.Part1, d10.Part2},
	11: {d11.Part1, d11.Part2},
	12: {d12.Part1, d12.Part2},
}

func fail(msg string) {
	fmt.Println("error:", msg)
	flag.Usage()
	os.Exit(1)
}

func main() {
	day := flag.Int("d", 0, "day to run (required)")
	part := flag.Int("p", 0, "part to run: 1 or 2 (default both)")
	example := flag.Bool("e", false, "use example.txt instead of puzzle.txt")
	flag.Usage = func() {
		fmt.Print(`usage: go run . -d <day> [-p 1|2] [-e]

  -d <day>   day to run (required)
  -p <1|2>   part to run (default both)
  -e         use example.txt instead of puzzle.txt
`)
	}
	flag.Parse()

	if flag.NArg() > 0 {
		fail(fmt.Sprintf("unexpected arguments: %v", flag.Args()))
	}

	parts, ok := days[*day]
	if !ok {
		fail(fmt.Sprintf("day %d not registered in main.go", *day))
	}

	if *part < 0 || *part > 2 {
		fail("part must be 1 or 2")
	}

	input := "puzzle"
	if *example {
		input = "example"
	}

	file := fmt.Sprintf("d%d/%s.txt", *day, input)
	if _, err := os.Stat(file); err != nil {
		fail(file + " not found")
	}

	for p := 1; p <= 2; p++ {
		if *part == 0 || *part == p {
			fmt.Printf("d%dp%d (%s): %d\n", *day, p, input, parts[p-1](file))
		}
	}
}
