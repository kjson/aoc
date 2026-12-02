package main

import (
	"fmt"

	"aoc2025/common"
	day1 "aoc2025/days/1"
)

func main() {
	lines, _ := common.ReadLinesNonEmpty("days/1/input1.txt")

	p1, _ := day1.Part1(lines)
	// p2, _ := day1.Part2(lines)
	fmt.Println("Part 1:", p1)
	// fmt.Println("Part 2:", p2)
}
