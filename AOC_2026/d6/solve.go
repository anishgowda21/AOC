package d6

import (
	"aoc_2026/set"
	"aoc_2026/util"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

type pt = [2]int

func con(s string) int {
	i, _ := strconv.Atoi(s)
	return i
}

func bfsHelper(adjacencyMap map[string]set.Set[string], start string) map[string]int {
	distances := make(map[string]int)
	queue := []string{start}
	distances[start] = 0

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		for _, neighbor := range adjacencyMap[curr].Get() {
			if _, visited := distances[neighbor]; visited {
				continue
			}

			distances[neighbor] = distances[curr] + 1
			queue = append(queue, neighbor)
		}
	}

	return distances
}

func Part1(file string) int {
	lines := util.ReadLines(file)
	connectionMap := make(map[string]set.Set[string])

	for _, line := range lines {
		l := strings.Split(line, "-")
		light := l[0]

		for lit := range strings.SplitSeq(l[1], ",") {
			if _, ok := connectionMap[light]; !ok {
				connectionMap[light] = set.NewSet[string]()
			}
			if _, ok := connectionMap[lit]; !ok {
				connectionMap[lit] = set.NewSet[string]()
			}
			connectionMap[light].Add(lit)
			connectionMap[lit].Add(light)
		}

	}
	n := int(math.Sqrt(float64(len(connectionMap))))

	corners := make([]string, 0)

	for node := range connectionMap {
		if len(connectionMap[node].Get()) == 2 {
			corners = append(corners, node)
		}
	}

	cornerA := corners[0]
	var cornerB string
	dA := bfsHelper(connectionMap, cornerA)
	for k, v := range dA {
		if slices.Contains(corners, k) && v == n-1 {
			cornerB = k
			break
		}
	}

	dB := bfsHelper(connectionMap, cornerB)

	/*
		Basically since the ligths are placed orthogonally the dist from corners to center is
		manhatten distance(grid lines)

		so
		if we consider a and b as corners then dist to center will be n for both

		cause we move half length in width and half in height

		if we take the row dist as r and col dist as c to other points for center

		distFromCornA = r+c
		distFromCornB = r+(n-1-c)

		but for center both distFromCornB and A is n as we move half of row and col to get to center

		so e can use n-1 directly
	*/

	for k := range connectionMap {
		if dA[k] == n-1 && dB[k] == n-1 {
			return con(k)
		}
	}

	return 0
}

func transForm(p pt, swap, fx, fy bool) pt {
	x, y := p[0], p[1]

	if swap {
		x, y = y, x
	}

	if fx {
		x = -x
	}
	if fy {
		y = -y
	}

	return pt{x, y}
}

func Part2(file string) int {
	lines := util.ReadLines(file)
	connectionMap := make(map[string]set.Set[string])

	for _, line := range lines {
		l := strings.Split(line, "-")
		light := l[0]

		for lit := range strings.SplitSeq(l[1], ",") {
			if _, ok := connectionMap[light]; !ok {
				connectionMap[light] = set.NewSet[string]()
			}
			if _, ok := connectionMap[lit]; !ok {
				connectionMap[lit] = set.NewSet[string]()
			}
			connectionMap[light].Add(lit)
			connectionMap[lit].Add(light)
		}

	}
	n := int(math.Sqrt(float64(len(connectionMap))))

	corners := make([]string, 0)

	for node := range connectionMap {
		if len(connectionMap[node].Get()) == 2 {
			corners = append(corners, node)
		}
	}

	cornerA := corners[0]
	var cornerB string
	dA := bfsHelper(connectionMap, cornerA)
	for k, v := range dA {
		if slices.Contains(corners, k) && v == n-1 {
			cornerB = k
			break
		}
	}

	dB := bfsHelper(connectionMap, cornerB)

	/*
		distFromCornA = r+c
		distFromCornB = r+(n-1-c)

		adding both
		dA+dB = 2r+n-1
		r = (dA+dB-n+1)/2

		subtracting
		dA-dB = 2c+1-n
		c = (dA-dB+n-1)/2
	*/

	cordMap := make(map[string]pt)
	for k := range connectionMap {
		a, b := dA[k], dB[k]

		r := (a + b - n + 1) / 2
		c := (a - b + n - 1) / 2

		cordMap[k] = [2]int{r, c}
	}

	targets := map[string]pt{
		"1": {47, 30},
		"2": {29, 59},
		"3": {56, 35},
	}

	// cords := slices.Collect(maps.Keys(cordMap))

	for _, swap := range []bool{false, true} {
		for _, fx := range []bool{false, true} {
			for _, fy := range []bool{false, true} {

				l1 := transForm(cordMap["1"], swap, fx, fy)
				dx := targets["1"][0] - l1[0]
				dy := targets["1"][1] - l1[1]

				ok := true

				for _, id := range []string{"2", "3"} {
					l := transForm(cordMap[id], swap, fx, fy)
					if l[0]+dx != targets[id][0] || l[1]+dy != targets[id][1] {
						ok = false
						break
					}
				}

				if ok {
					p := transForm(cordMap["2026"], swap, fx, fy)
					fmt.Println(p[0]+dx, p[1]+dy)
					return 1
				}
			}
		}
	}

	return 0
}
