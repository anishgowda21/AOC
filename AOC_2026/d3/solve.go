package d3

import (
	"aoc_2026/set"
	"fmt"
	"os"
	"strings"
)

func Part1(file string) int {
	dataBytes, _ := os.ReadFile(file)
	var sb strings.Builder
	row, cols := 0, 0
	for _, line := range strings.Split(string(dataBytes), "\n") {
		if cols == 0 {
			cols = len(line)
		}
		if line != "" {
			sb.WriteString(line)
			row++
		}
	}

	fMap := sb.String()
	fmt.Println(fMap)
	count := 0
	currRow := 1
	for i := range len(fMap) {

		if i == (cols*currRow - 1) {
			currRow++
			continue
		}

		if fMap[i] != '#' {
			continue
		}

		fmt.Printf("Found # with i in %d\n", i)

		for j := i + 1; j < cols*currRow; j++ {
			if fMap[j] != '#' {
				continue
			}
			fmt.Printf("Found # with j in %d\n", j)
			dis := j - i

			pos1 := i + (dis * cols)
			pos2 := j + (dis * cols)
			fmt.Printf("Found  p1 p2 must be %d and %d\n", pos1, pos2)
			if pos1 < len(fMap)-1 && pos2 < len(fMap) && fMap[pos1] == '#' && fMap[pos2] == '#' {
				fmt.Printf("Found # with p1 p2 in %d and %d\n", pos1, pos2)
				count++
			}
		}

	}

	return count
}

func Part2(file string) int {
	dataBytes, _ := os.ReadFile(file)
	fMap := strings.Split(string(dataBytes), "\n")
	s := set.NewSet[[2]int]()

	for i := range len(fMap) {
		for j := range len(fMap[i]) {
			if fMap[i][j] == '#' {
				s.Add([2]int{i, j})
			}
		}
	}

	count := 0

	for _, p := range s.Get() {
		for _, q := range s.Get() {
			if p == q {
				continue
			}

			dr, dc := (p[0] - q[0]), (p[1] - q[1])

			r1 := [2]int{p[0] - dc, p[1] + dr}
			r2 := [2]int{q[0] - dc, q[1] + dr}

			if s.Contains(r1) && s.Contains(r2) {
				count++
			}
		}
	}

	return count / 4
}
