package main

import (
	"fmt"
	"os"
	"strconv"
)

var days = [][2]func(string) any{
	{day01Part1, day01Part2},
	{day02Part1, day02Part2},
	{day03Part1, day03Part2},
	{day04Part1, day04Part2},
	{day05Part1, day05Part2},
	{day06Part1, day06Part2},
	{day07Part1, day07Part2},
	{day08Part1, day08Part2},
	{day09Part1, day09Part2},
	{day10Part1, day10Part2},
	{day11Part1, day11Part2},
	{day12Part1, day12Part2},
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: go run . <day>")
		os.Exit(1)
	}
	day, err := strconv.Atoi(os.Args[1])
	if err != nil || day < 1 || day > len(days) {
		fmt.Println("no such day")
		os.Exit(1)
	}
	input, err := os.ReadFile(fmt.Sprintf("../inputs/%02d.txt", day))
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Println("part 1:", days[day-1][0](string(input)))
	fmt.Println("part 2:", days[day-1][1](string(input)))
}
