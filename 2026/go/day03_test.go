package main

import (
	"reflect"
	"testing"
)

func TestParseGrid(t *testing.T) {
	got := parseGrid("#.\n.#\n")
	want := [][]bool{{true, false}, {false, true}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseGrid = %v, want %v", got, want)
	}
}

func TestDay03Part1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"one: corners", "#...#\n.....\n.....\n.....\n#...#\n", 1},
		{"one: offset", ".#..#\n.....\n.....\n.#..#\n.....\n", 1},
		{"one: small", ".....\n.....\n.##..\n.##..\n.....\n", 1},
		{"one: noisy", "#.###\n.##.#\n##.##\n.#.#.\n.##.#\n", 1},
		{"two: nested", "#..#\n.##.\n.##.\n#..#\n", 2},
		{"two: shared corner", "#...#\n.....\n..#.#\n.....\n#.#.#\n", 2},
		{"two: overlapping", "#...#..\n.......\n..#...#\n.......\n#...#..\n.......\n..#...#\n", 2},
		{"two: separate", ".##..\n.##.#\n.....\n#.##.\n..##.\n", 2},
		{"five", "#.#.#\n.....\n#.#.#\n.....\n#.#.#\n", 5},
		{"thirty", "#####\n#####\n#####\n#####\n#####\n", 30},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := day03Part1(tc.input); got != tc.want {
				t.Errorf("day03Part1 = %v, want %d", got, tc.want)
			}
		})
	}
}

func TestDay03Part2(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"one: aligned", "#...#\n.....\n.....\n.....\n#...#\n", 1},
		{"one: tilted", ".#...\n....#\n.....\n#....\n...#.\n", 1},
		{"one: diamond", "..#..\n.....\n#...#\n.....\n..#..\n", 1},
		{"one: large tilted", "....#..\n.......\n#......\n.......\n......#\n.......\n..#....\n", 1},
		{"six: aligned", "#..#..#\n.......\n.......\n#..#..#\n.......\n.......\n#..#..#\n", 6},
		{"six: tilted", "..#....\n....#..\n.#....#\n...#...\n#....#.\n..#....\n....#..\n", 6},
		{"five: noisy", "#.###\n.##.#\n##.##\n.#.#.\n.##.#\n", 5},
		{"196: solid", "#######\n#######\n#######\n#######\n#######\n#######\n#######\n", 196},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := day03Part2(tc.input); got != tc.want {
				t.Errorf("day03Part2 = %v, want %d", got, tc.want)
			}
		})
	}
}
