package d10

import (
	"aoc_2026/util"
	"container/heap"
	"fmt"
	"math/bits"
	"strings"
)

type Cords struct {
	X int
	Y int
}

type Robot struct {
	Cells   []Cords
	Start   int
	Shelter int
}

var dirs = []Cords{
	{-1, 0}, // up
	{1, 0},  // down
	{0, 1},  // right
	{0, -1}, // left
}

func bitsFor(n int) uint {
	return uint(bits.Len(uint(n - 1)))
}

type Packer struct {
	shift []uint
	width []uint
}

type Item struct {
	f, g int
	key  uint64
}

type PQ []Item

func (q PQ) Len() int           { return len(q) }
func (q PQ) Less(i, j int) bool { return q[i].f < q[j].f }
func (q PQ) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *PQ) Push(x any)        { *q = append(*q, x.(Item)) }
func (q *PQ) Pop() any {
	old := *q
	n := len(old)
	it := old[n-1]
	*q = old[:n-1]
	return it
}

func newPacker(robots []Robot) Packer {
	p := Packer{
		shift: make([]uint, len(robots)),
		width: make([]uint, len(robots)),
	}
	var off uint
	for i, r := range robots {
		p.shift[i] = off
		p.width[i] = bitsFor(len(r.Cells))
		off += p.width[i]
	}
	return p
}

func (p Packer) pack(pos []int) uint64 {
	var key uint64
	for i, c := range pos {
		key |= uint64(c) << p.shift[i]
	}
	return key
}

func (p Packer) unpack(key uint64, pos []int) {
	for i := range pos {
		pos[i] = int((key >> p.shift[i]) & (1<<p.width[i] - 1))
	}
}

func bfs(maze [][]rune, start Cords) [][]int {
	dist := make([][]int, len(maze))
	for i := range dist {
		dist[i] = make([]int, len(maze[i]))
		for j := range dist[i] {
			dist[i][j] = -1
		}
	}

	queue := []Cords{start}

	dist[start.X][start.Y] = 0

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		for _, d := range dirs {
			next := Cords{
				curr.X + d.X,
				curr.Y + d.Y,
			}

			if next.X < 0 || next.X >= len(maze) || next.Y < 0 || next.Y >= len(maze[next.X]) {
				continue
			}

			if maze[next.X][next.Y] == '#' || dist[next.X][next.Y] != -1 {
				continue
			}

			dist[next.X][next.Y] = dist[curr.X][curr.Y] + 1
			queue = append(queue, next)
		}
	}

	return dist
}

func getCost1(s string) int {
	maze := [][]rune{}
	for l := range strings.SplitSeq(strings.TrimSpace(s), "\n") {
		maze = append(maze, []rune(l))
	}

	total := 0

	for i := range maze {
		for j := range maze[i] {
			if maze[i][j] != '@' {
				continue
			}

			dist := bfs(maze, Cords{i, j})
			for x := range maze {
				for y := range maze[x] {
					if maze[x][y] == 'S' && dist[x][y] != -1 {
						total += dist[x][y]
					}
				}
			}

		}
	}

	return total
}

func parseRobots(maze [][]rune) []Robot {
	robots := []Robot{}

	for i := range maze {
		for j := range maze[i] {
			if maze[i][j] != '@' {
				continue
			}

			dist := bfs(maze, Cords{i, j})
			r := Robot{Start: -1, Shelter: -1}

			for x := range maze {
				for y := range maze[x] {
					if dist[x][y] == -1 {
						continue
					}
					idx := len(r.Cells)
					r.Cells = append(r.Cells, Cords{x, y})

					if x == i && y == j {
						r.Start = idx
					}
					if maze[x][y] == 'S' {
						r.Shelter = idx
					}
				}
			}

			robots = append(robots, r)
		}
	}

	return robots
}

func buildMoves(r Robot) []int {
	idx := make(map[Cords]int, len(r.Cells))
	for i, c := range r.Cells {
		idx[c] = i
	}

	next := make([]int, len(r.Cells)*4)
	for i, c := range r.Cells {
		for d, dd := range dirs {
			n := Cords{c.X + dd.X, c.Y + dd.Y}
			if j, ok := idx[n]; ok {
				next[i*4+d] = j
			} else {
				next[i*4+d] = i
			}
		}
	}
	return next
}

func buildDist(maze [][]rune, r Robot) []int {
	d := bfs(maze, r.Cells[r.Shelter])
	out := make([]int, len(r.Cells))
	for i, c := range r.Cells {
		out[i] = d[c.X][c.Y]
	}
	return out
}

func heuristic(dist [][]int, pos []int) int {
	h := 0
	for r, p := range pos {
		h = max(h, dist[r][p])
	}
	return h
}

func getCost2(s string) int {
	maze := [][]rune{}
	for l := range strings.SplitSeq(strings.TrimSpace(s), "\n") {
		maze = append(maze, []rune(l))
	}

	robots := parseRobots(maze)

	n := len(robots)
	moves := make([][]int, n)
	dist := make([][]int, n)
	start := make([]int, n)
	for i, r := range robots {
		moves[i] = buildMoves(r)
		dist[i] = buildDist(maze, r)
		start[i] = r.Start
	}

	p := newPacker(robots)
	pos := make([]int, n)
	npos := make([]int, n)

	best := map[uint64]int{}
	pq := &PQ{}

	startKey := p.pack(start)
	best[startKey] = 0
	heap.Push(pq, Item{f: heuristic(dist, start), g: 0, key: startKey})

	expanded := 0
	for pq.Len() > 0 {
		it := heap.Pop(pq).(Item)

		if it.g > best[it.key] {
			continue
		}

		p.unpack(it.key, pos)
		h := heuristic(dist, pos)
		if h == 0 {
			fmt.Println("robots:", n, "answer:", it.g, "expanded:", expanded)
			return it.g
		}
		expanded++

		for d := 0; d < 4; d++ {
			for r := 0; r < n; r++ {
				npos[r] = moves[r][pos[r]*4+d]
			}
			nk := p.pack(npos)
			ng := it.g + 1
			if old, ok := best[nk]; ok && old <= ng {
				continue
			}
			best[nk] = ng
			heap.Push(pq, Item{f: ng + heuristic(dist, npos), g: ng, key: nk})
		}
	}

	return -1

}

func Part1(file string) int {
	content := util.ReadFile(file)
	total := 1
	for m := range strings.SplitSeq(content, "\n\n") {
		total *= getCost1(m)
	}
	return total
}

func Part2(file string) int {
	content := util.ReadFile(file)
	total := 1
	for m := range strings.SplitSeq(content, "\n\n") {
		total *= getCost2(m)
	}
	return total
}
