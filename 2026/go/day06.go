package main

import "strings"

func parseEntries(input string) map[int][]int {
	neighbors := make(map[int][]int)
	for line := range strings.FieldsSeq(input) {
		left, right, _ := strings.Cut(line, "-")

		from := number(left)
		for n := range strings.SplitSeq(right, ",") {
			to := number(n)
			neighbors[from] = append(neighbors[from], to)
			neighbors[to] = append(neighbors[to], from)
		}
	}

	return neighbors
}

func day06Part1(input string) any {
	neighbors := parseEntries(input)

	// find 4 corners of graph
	corners := []int{}
	distance := map[int]int{}
	for light, nbrs := range neighbors {
		if len(nbrs) == 2 {
			corners = append(corners, light)
			distance[light] = 0
		}
	}

	queue := corners

	last := 0

	for len(queue) > 0 {
		last = queue[0]
		queue = queue[1:]

		for _, n := range neighbors[last] {
			if _, ok := distance[n]; !ok {
				distance[n] = distance[last] + 1
				queue = append(queue, n)
			}
		}
	}

	return last
}

func day06Part2(input string) any {
	return 0
}
