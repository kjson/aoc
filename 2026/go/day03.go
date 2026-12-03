package main

import "strings"

func parseGrid(input string) [][]bool {
	rows := strings.Fields(input)

	grid := make([][]bool, len(rows))
	for r, row := range rows {
		grid[r] = make([]bool, len(row))
		for c := range len(row) {
			grid[r][c] = row[c] == '#'
		}
	}

	return grid
}

func day03Part1(input string) any {
	count := 0
	grid := parseGrid(input)

	for r, row := range grid {
		for c, tree := range row {
			if tree {
				for d := 1; r+d < len(grid) && c+d < len(row); d++ {
					if row[c+d] && grid[r+d][c] && grid[r+d][c+d] {
						count += 1
					}
				}
			}
		}
	}

	return count
}

func day03Part2(input string) any {
	count := 0
	grid := parseGrid(input)

	for r, row := range grid {
		for c, tree := range row {
			if tree {
				for dr := 0; r+dr < len(grid) && c-dr >= 0; dr++ {
					for dc := 1; r+dr+dc < len(grid) && c+dc < len(row); dc++ {
						if grid[r+dr][c+dc] && grid[r+dc][c-dr] && grid[r+dr+dc][c+dc-dr] {
							count += 1
						}
					}
				}
			}
		}
	}

	return count
}
