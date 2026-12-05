package d5

import (
	"aoc_2026/set"
	"aoc_2026/util"
	"fmt"
	"math"
	"strconv"
	"strings"
)

func con(s string) int {
	i, _ := strconv.Atoi(s)
	return i
}

func handleOps(ops []string) int {
	sum := "0"

	for _, op := range ops {
		op = strings.TrimPrefix(op, "[")
		op = strings.TrimSuffix(op, "]")

		if strings.HasPrefix(op, "*") {
			a := con(sum) * con(op[1:])
			sum = fmt.Sprint(a)
			continue
		}

		if strings.HasPrefix(op, "/") {
			a := int(math.Floor(float64(con(sum)) / float64(con(op[1:]))))
			sum = fmt.Sprint(a)
			continue
		}

		if strings.Contains(op, "->") {
			sp := strings.Split(op, "->")
			sum = strings.ReplaceAll(sum, sp[0], sp[1])
			continue
		}

		if op == "oct" {
			sum = fmt.Sprintf("%o", con(sum))
			continue
		}

		if op == "bksp" {
			if sum == "0" || len(sum) == 1 {
				sum = "0"
			} else {
				sum = sum[:len(sum)-1]
			}
			continue
		}

		if sum == "0" {
			sum = op
		} else {
			sum += op
		}
	}

	return con(sum)
}

func press(val int, op string) int {
	sum := strconv.Itoa(val)

	op = strings.TrimPrefix(op, "[")
	op = strings.TrimSuffix(op, "]")

	if strings.HasPrefix(op, "*") {
		a := con(sum) * con(op[1:])
		temp := fmt.Sprint(a)
		if len(temp) <= 4 {
			sum = temp
		}
	} else if strings.HasPrefix(op, "/") {
		a := int(math.Floor(float64(con(sum)) / float64(con(op[1:]))))
		temp := fmt.Sprint(a)
		if len(temp) <= 4 {
			sum = temp
		}
	} else if strings.Contains(op, "->") {
		sp := strings.Split(op, "->")

		sum = strings.ReplaceAll(sum, sp[0], sp[1])
	} else if op == "oct" {
		temp := fmt.Sprintf("%o", con(sum))
		if len(temp) <= 4 {
			sum = temp
		}
	} else if op == "bksp" {
		if sum == "0" || len(sum) == 1 {
			sum = "0"
		} else {
			sum = sum[:len(sum)-1]
		}
	} else {
		if sum == "0" {
			sum = op
		} else {
			if len(sum) < 4 {
				sum += op
			}
		}
	}

	return con(sum)
}

func Part1(file string) int {
	line := strings.Split(util.ReadLines(file)[0], " ")

	nums := set.NewSet[int]()

	for i := range len(line) {
		for j := range len(line) {
			for k := range len(line) {
				a := handleOps([]string{line[i], line[j], line[k]})
				nums.Add(a)
			}
		}
	}

	total := 0
	for _, i := range nums.Get() {
		total += i
	}

	return total
}

func Part2(file string) int {
	line := strings.Split(util.ReadLines(file)[0], " ")

	var visited [10000]bool
	queue := []int{0}

	visited[0] = true

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		for _, op := range line {
			next := press(cur, op)
			if !visited[next] {
				visited[next] = true
				queue = append(queue, next)
			}
		}
	}
	total := 0
	for i, v := range visited {
		if v {
			total += i
		}
	}

	return total
}
