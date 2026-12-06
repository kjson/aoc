package main

import (
	"strconv"
	"strings"
)

func parseButtons(input string) []string {
	fields := strings.Fields(input)

	buttons := make([]string, len(fields))
	for i, field := range fields {
		buttons[i] = strings.Trim(field, "[]")
	}

	return buttons
}

func number(digits string) int {
	n, err := strconv.Atoi(digits)
	if err != nil {
		panic(err)
	}

	return n
}

func press(button string, currentValue int) int {
	switch {
	case button == "bksp":
		return currentValue / 10
	case button == "oct":
		return number(strconv.FormatInt(int64(currentValue), 8))
	case button[0] == '*':
		return currentValue * number(button[1:])
	case button[0] == '/':
		return currentValue / number(button[1:])
	case strings.Contains(button, "->"):
		from, to, _ := strings.Cut(button, "->")
		return number(strings.ReplaceAll(strconv.Itoa(currentValue), from, to))
	default:
		return number(strconv.Itoa(currentValue) + button)
	}
}

func day05Part1(input string) any {
	buttons := parseButtons(input)

	seen := make(map[int]bool)
	seen[0] = true
	for _, b1 := range buttons {
		p1 := press(b1, 0)
		seen[p1] = true
		for _, b2 := range buttons {
			p2 := press(b2, p1)
			seen[p2] = true
			for _, b3 := range buttons {
				p3 := press(b3, p2)
				seen[p3] = true
			}
		}
	}

	sum := 0
	for k, _ := range seen {
		sum += k
	}

	return sum
}

func day05Part2(input string) any {
	buttons := parseButtons(input)

	seen := make(map[int]bool)
	todo := []int{0}
	for len(todo) > 0 {
		// pop
		current_value := todo[len(todo)-1]
		todo = todo[:len(todo)-1]

		for _, button := range buttons {
			next_value := press(button, current_value)
			if !seen[next_value] && next_value < 10000 {
				seen[next_value] = true
				todo = append(todo, next_value)
			}
		}
	}

	sum := 0
	for k, _ := range seen {
		sum += k
	}

	return sum

}
