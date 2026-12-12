package d12

import (
	"aoc_2026/util"
	"container/heap"
	"strings"
)

type Cords struct {
	X int
	Y int
}

type Edge struct{ to, cost int }

var dirs = []Cords{
	{-1, 0}, // up
	{1, 0},  // down
	{0, 1},  // right
	{0, -1}, // left
}

const (
	Top = iota
	Bottom
	Left
	Right
)

type Item struct{ node, dist int }

type MinHeap []Item

func (h MinHeap) Len() int           { return len(h) }
func (h MinHeap) Less(i, j int) bool { return h[i].dist < h[j].dist }
func (h MinHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *MinHeap) Push(x any)        { *h = append(*h, x.(Item)) }
func (h *MinHeap) Pop() any {
	old := *h
	last := old[len(old)-1]
	*h = old[:len(old)-1]
	return last
}

type roomMap struct {
	recursionMap [][]rune
	mundaneMap   [][]rune
	roomTable    [4][4]int
}

func roomTable(maze [][]rune) (t [4][4]int) {
	last := len(maze) - 1
	mid := len(maze) / 2

	doors := [4]Cords{{0, mid}, {last, mid}, {mid, 0}, {mid, last}}

	for i, from := range doors {
		dist := bfs(maze, from)
		for j, to := range doors {
			t[i][j] = dist[to.X][to.Y]
		}
	}
	return t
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

func dijkstra(graph [][]Edge, start int) []int {
	dist := make([]int, len(graph))
	for i := range dist {
		dist[i] = -1
	}
	dist[start] = 0

	pq := &MinHeap{{start, 0}}
	for pq.Len() > 0 {
		curr := heap.Pop(pq).(Item)
		if curr.dist > dist[curr.node] {
			continue // old entry, a shorter one was found
		}

		for _, e := range graph[curr.node] {
			d := curr.dist + e.cost
			if dist[e.to] == -1 || d < dist[e.to] {
				dist[e.to] = d
				heap.Push(pq, Item{e.to, d})
			}
		}
	}
	return dist
}

func parseMap(f string) map[rune]roomMap {
	roomLines := strings.Split(f, "\n\n\n")

	rMap := map[rune]roomMap{}

	for _, room := range roomLines {
		parts := strings.Split(room, "\n\n")
		name, recMap, munMap := parts[0], parts[1], parts[2]
		_, name, _ = strings.Cut(name, "Room \"")
		rName := rune(name[0])

		entry := roomMap{}
		for r := range strings.SplitSeq(recMap, "\n") {
			entry.recursionMap = append(entry.recursionMap, []rune(r))
		}
		for m := range strings.SplitSeq(munMap, "\n") {
			entry.mundaneMap = append(entry.mundaneMap, []rune(m))
		}
		entry.roomTable = roomTable(entry.mundaneMap)
		rMap[rName] = entry
	}

	return rMap
}

func compose(pattern [][]rune, tables map[rune][4][4]int) (t [4][4]int) {
	n := len(pattern)

	id := func(r, c, door int) int { return (r*n+c)*4 + door }
	graph := make([][]Edge, n*n*4)
	link := func(a, b, cost int) { graph[a] = append(graph[a], Edge{b, cost}) }

	for r := range n {
		for c := range n {
			child := tables[pattern[r][c]]

			for from := range 4 {
				for to := range 4 {
					if from != to && child[from][to] != -1 {
						link(id(r, c, from), id(r, c, to), child[from][to])
					}
				}
			}

			if c+1 < n {
				link(id(r, c, Right), id(r, c+1, Left), 1)
				link(id(r, c+1, Left), id(r, c, Right), 1)
			}

			if r+1 < n {
				link(id(r, c, Bottom), id(r+1, c, Top), 1)
				link(id(r+1, c, Top), id(r, c, Bottom), 1)
			}
		}
	}

	mid := n / 2
	doors := [4]int{id(0, mid, Top), id(n-1, mid, Bottom), id(mid, 0, Left), id(mid, n-1, Right)}

	for i, from := range doors {
		dist := dijkstra(graph, from)
		for j, to := range doors {
			t[i][j] = dist[to]
		}
	}

	return t
}

func Part1(file string) int {
	f := util.ReadFile(file)

	rMap := parseMap(f)

	tables := map[rune][4][4]int{}
	for name, room := range rMap {
		tables[name] = room.roomTable
	}

	for range 9 {
		next := map[rune][4][4]int{}
		for name, room := range rMap {
			next[name] = compose(room.recursionMap, tables)
		}
		tables = next
	}

	return tables['T'][Left][Right]
}

func Part2(file string) int {
	lines := util.ReadLines(file)
	_ = lines
	return 0
}
