package d7

import (
	"aoc_2026/util"
	"fmt"
	"log"
	"strconv"
	"strings"
)

func con(s string) int {
	i, _ := strconv.Atoi(s)
	return i
}

func tryResolve(ins []string, known map[string][2]int) bool {
	switch {
	case len(ins) == 4 && ins[2] == "at":
		target := ins[0]
		sX, sY, _ := strings.Cut(ins[3], ",")
		known[target] = [2]int{con(sX), con(sY)}
		return true

	case len(ins) == 5 && ins[3] == "from":
		target := ins[0]
		from := ins[4]

		sX, sY, _ := strings.Cut(ins[2], ",")
		fromCords, ok := known[from]
		if !ok {
			return false
		}
		known[target] = [2]int{fromCords[0] + con(sX), fromCords[1] + con(sY)}
		return true

	case len(ins) == 6 && ins[2] == "between":
		target := ins[0]
		b1 := ins[3]
		b2 := ins[5]

		b1Cords, ok := known[b1]
		if !ok {
			return false
		}
		b2Cords, ok := known[b2]
		if !ok {
			return false
		}
		known[target] = [2]int{(b1Cords[0] + b2Cords[0]) / 2, (b1Cords[1] + b2Cords[1]) / 2}
		return true
	default:
		log.Println("unparsed:", ins)
		return false
	}

}

func Part1(file string) int {
	lines := util.ReadLines(file)
	var pending [][]string
	for _, line := range lines {
		pending = append(pending, strings.Fields(line))
	}
	known := make(map[string][2]int)
	iter := 0
	for ; iter < 1000; iter++ {
		if _, ok := known["SHOVEL"]; ok {
			break
		}

		next := pending[:0]
		for _, ins := range pending {
			if !tryResolve(ins, known) {
				next = append(next, ins)
			}
		}

		pending = next

	}
	fmt.Printf("Iter: %d\n", iter)
	fmt.Println(known["SHOVEL"])
	return 0
}

func Part2(file string) int {
	/*
		Accepted defete here lol was forced to use Z3 since the overlapping (same point diff name)
		Did not notice it and used python with Z3 will give this one to AOC lol.
	*/

	return 0
}
