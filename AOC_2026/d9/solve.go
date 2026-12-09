package d9

import (
	"aoc_2026/util"
	"slices"
)

const (
	RuledOut = -1
	Open     = 0
	Demanded = 1
)

const (
	Contradiction = -1
	NoChange      = 0
	Placed        = 1
)

const (
	top = iota
	bottom
	right
	left
)

var dir = map[rune][4]int{
	'|': {1, 1, 0, 0},
	'-': {0, 0, 1, 1},
	'F': {0, 1, 1, 0},
	'7': {0, 1, 0, 1},
	'L': {1, 0, 1, 0},
	'J': {1, 0, 0, 1},
}

var baseCost = map[rune]int{
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
}

var delta = [4][2]int{
	top:    {-1, 0},
	bottom: {1, 0},
	right:  {0, 1},
	left:   {0, -1},
}

var opp = [4]int{top: bottom, bottom: top, right: left, left: right}

func getCost(board [][]rune) int {
	total := 0
	for i := range board {
		for j, c := range board[i] {
			if c == '#' || c == '.' {
				continue
			}
			total += baseCost[c] * (1 + i + 1000*j)
		}
	}
	return total
}

func candidates(i, j int, board [][]rune) []rune {
	var cell [4]int

	if i == 0 {
		cell[top] = RuledOut
	} else {
		n := board[i-1][j]

		switch {
		case n == '#':
			cell[top] = RuledOut
		case n == '.':
		case dir[n][bottom] == 1:
			cell[top] = Demanded
		default:
			cell[top] = RuledOut
		}
	}

	if i == len(board)-1 {
		cell[bottom] = RuledOut
	} else {
		n := board[i+1][j]

		switch {
		case n == '#':
			cell[bottom] = RuledOut
		case n == '.':
		case dir[n][top] == 1:
			cell[bottom] = Demanded
		default:
			cell[bottom] = RuledOut
		}
	}

	if j == len(board[i])-1 {
		cell[right] = RuledOut
	} else {
		n := board[i][j+1]
		switch {
		case n == '#':
			cell[right] = RuledOut
		case n == '.':
		case dir[n][left] == 1:
			cell[right] = Demanded
		default:
			cell[right] = RuledOut
		}
	}

	if j == 0 {
		cell[left] = RuledOut
	} else {
		n := board[i][j-1]
		switch {
		case n == '#':
			cell[left] = RuledOut
		case n == '.':
		case dir[n][right] == 1:
			cell[left] = Demanded
		default:
			cell[left] = RuledOut
		}
	}

	shapes := []rune{}
	for k, v := range dir {
		ok := true
		for d := range 4 {
			if (cell[d] == Demanded && v[d] == 0) || (cell[d] == RuledOut && v[d] == 1) {
				ok = false
				break
			}
		}
		if ok {
			shapes = append(shapes, k)
		}
	}

	return shapes
}

func findTrace(i, j int, board [][]rune) int {
	c := candidates(i, j, board)
	switch {
	case len(c) == 1:
		board[i][j] = c[0]
		return Placed
	case len(c) > 1:
		return NoChange
	}
	return Contradiction
}

func propagate(board [][]rune) bool {
	for {
		changed := false
		for i := range board {
			for j := range board[i] {
				if board[i][j] == '.' {
					res := findTrace(i, j, board)
					if res == Contradiction {
						return false
					}
					if res == Placed {
						changed = true
					}
				}
			}
		}
		if !changed {
			return true
		}

	}
}

func cloneBoard(board [][]rune) [][]rune {
	newBoard := make([][]rune, 0, len(board))

	for _, b := range board {
		newBoard = append(newBoard, slices.Clone(b))
	}

	return newBoard
}

func isSingleLoop(board [][]rune, si, sj, count int) bool {
	c := board[si][sj]
	if c == '.' || c == '#' {
		return false
	}

	d := -1
	for k := 0; k < 4; k++ {
		if dir[c][k] == 1 {
			d = k
			break
		}
	}

	i, j, steps := si, sj, 0

	for {
		i += delta[d][0]
		j += delta[d][1]
		steps++

		if steps > count {
			return false
		}

		if i < 0 || i >= len(board) || j < 0 || j >= len(board[i]) {
			return false
		}

		n := board[i][j]
		if n == '#' || n == '.' {
			return false
		}

		in := opp[d]

		if dir[n][in] == 0 {
			return false
		}

		if i == si && j == sj {
			return steps == count
		}

		for k := 0; k < 4; k++ {
			if k != in && dir[n][k] == 1 {
				d = k
				break
			}
		}
	}
}

func hasShortCycle(board [][]rune, count int) bool {
	seen := make([][]bool, len(board))
	for i := range seen {
		seen[i] = make([]bool, len(board[i]))
	}

	for si := range board {
		for sj, c := range board[si] {
			if c == '.' || c == '#' || seen[si][sj] {
				continue
			}

			d := -1
			for k := 0; k < 4; k++ {
				if dir[c][k] == 1 {
					d = k
					break
				}
			}

			i, j, steps := si, sj, 0
			for {
				seen[i][j] = true
				i += delta[d][0]
				j += delta[d][1]
				steps++

				if i < 0 || i >= len(board) || j < 0 || j >= len(board[i]) {
					break
				}
				if i == si && j == sj {
					if steps < count {
						return true
					}
					break
				}

				n := board[i][j]
				if n == '.' || n == '#' || seen[i][j] {
					break
				}

				in := opp[d]
				if dir[n][in] == 0 {
					break
				}
				for k := 0; k < 4; k++ {
					if k != in && dir[n][k] == 1 {
						d = k
						break
					}
				}
			}
		}
	}
	return false
}

func search(board [][]rune, si, sj, count int) [][]rune {
	if !propagate(board) || hasShortCycle(board, count) {
		return nil
	}

	bi, bj, best := -1, -1, 7
	var bc []rune

	for i := range board {
		for j := range board[i] {
			if board[i][j] != '.' {
				continue
			}

			c := candidates(i, j, board)
			if len(c) < best {
				bi, bj, best, bc = i, j, len(c), c
			}
		}
	}

	if bi == -1 {
		if isSingleLoop(board, si, sj, count) {
			return board
		}
		return nil
	}

	for _, shape := range bc {
		nb := cloneBoard(board)
		nb[bi][bj] = shape
		if res := search(nb, si, sj, count); res != nil {
			return res
		}
	}

	return nil
}

func Part1(file string) int {
	lines := util.ReadLines(file)
	board := [][]rune{}

	for _, line := range lines {
		board = append(board, []rune(line))
	}

	_ = propagate(board)

	cost := getCost(board)

	return cost
}

func Part2(file string) int {
	lines := util.ReadLines(file)
	board := [][]rune{}

	for _, line := range lines {
		board = append(board, []rune(line))
	}

	_ = propagate(board)

	startI, startJ, count, found := 0, 0, 0, false

	for i := range board {
		for j := range board[i] {
			if board[i][j] == '#' {
				continue
			}
			if !found {
				startI, startJ = i, j
				found = true
			}
			count++
		}
	}

	solved := search(board, startI, startJ, count)
	if solved == nil {
		return 0
	}

	cost := getCost(solved)

	return cost
}
