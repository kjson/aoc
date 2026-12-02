package day1

import (
	"fmt"
	"strconv"
)

func Part1(lines []string) (int, error) {

	currentValue := 50
	numberOfZeroes := 0

	for _, line := range lines {

		if len(line) < 2 {
			return 0, fmt.Errorf("invalid line: %s", line)
		}
		dir := line[0]
		if dir != 'L' && dir != 'R' {
			return 0, fmt.Errorf("invalid direction: %s", line)
		}
		dist, err := strconv.Atoi(line[1:])
		if err != nil || dist < 0 || dist > 99 {
			return 0, fmt.Errorf("invalid distance: %s", line)
		}

		if dir == 'L' {
			currentValue -= dist
		} else {
			currentValue += dist
		}

		currentValue = ((currentValue % 100) + 100) % 100

		if currentValue == 0 {
			numberOfZeroes++
		}
	}

	return numberOfZeroes, nil
}
