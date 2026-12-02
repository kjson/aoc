package day1

import (
	"testing"
)

func TestPart1(t *testing.T) {
	input := []string{
		"L68",
		"L30",
		"R48",
		"L5",
		"R60",
		"L55",
		"L1",
		"L99",
		"R14",
		"L82",
	}

	expected := 3
	result, err := Part1(input)

	if err != nil {
		t.Fatalf("Part1() returned an error: %v", err)
	}

	if result != expected {
		t.Errorf("Part1() = %d; want %d", result, expected)
	}
}
