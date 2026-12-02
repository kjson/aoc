package main

import (
	"slices"
	"strings"
)

const pattern = "roygbv"
const greedyOrder = "rvbgyo"

func distanceBetweenPoints(start, destination byte) int {
	from := strings.IndexByte(pattern, start)
	to := strings.IndexByte(pattern, destination)

	distance := (to - from + len(pattern)) % len(pattern)
	if distance == 0 {
		return len(pattern)
	}
	return distance
}

func day02Part1(input string) any {
	total := 0
	current := byte('r')
	for _, next := range []byte(strings.TrimSpace(input)) {
		total += distanceBetweenPoints(current, next)
		current = next
	}
	return total
}

func day02Part2(input string) any {
	program := []byte(strings.TrimSpace(input))
	slices.SortFunc(program, func(a, b byte) int { return strings.IndexByte(greedyOrder, a) - strings.IndexByte(greedyOrder, b) })

	total := 0
	current := byte('r')
	for _, next := range program {
		total += distanceBetweenPoints(current, next)
		current = next
	}
	return total

}
