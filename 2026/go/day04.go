package main

import (
	"iter"
	"slices"
	"strings"
)

// o ?  ?  v ?  ?  ?  y
// o c1 c2 v c3 c4 c5 y
// (o, c1), (c1, c2), (c2, v), (v, c3), (c3, c4), (c4, c5), (c5, y)
// (o, v), (v, y), (y, v), (v, o)
// ovyvo

func sequences(colors string, n int) iter.Seq[string] {
	return func(yield func(string) bool) {
		buf := make([]byte, n)

		// recursely yield the cartesian product
		var fill func(position int) bool
		fill = func(position int) bool {
			if position == n {
				return yield(string(buf))
			}
			for i := range len(colors) {
				buf[position] = colors[i]
				if !fill(position + 1) {
					return false
				}
			}
			return true
		}

		fill(0)
	}
}

func check(sequence, barcode string) bool {
	for i := range len(barcode) {
		if barcode[i] != '?' && barcode[i] != sequence[i%len(sequence)] {
			return false
		}
	}

	return true
}

func knownColors(barcode string) string {
	var colors []byte
	for i := range len(barcode) {
		if barcode[i] != '?' && !slices.Contains(colors, barcode[i]) {
			colors = append(colors, barcode[i])
		}
	}

	// A fully illegible barcode can be printed with any color.
	if len(colors) == 0 {
		return "r"
	}

	return string(colors)
}

// fewestInstructions returns the length of the shortest sequence that prints the barcode.
func fewestInstructions(barcode string) int {
	colors := knownColors(barcode)
	for n := 1; n <= len(barcode); n++ {
		for seq := range sequences(colors, n) {
			if check(seq, barcode) {
				return n
			}
		}
	}

	return len(barcode)
}

func day04Part1(input string) any {
	total := 0
	for _, barcode := range strings.Fields(input) {
		total += fewestInstructions(barcode)
	}

	return total
}

func check2(barcode string, length int) bool {
	for i := 0; i < length; i++ {
		first := byte('?')
		for j := i; j < len(barcode); j += length {
			if barcode[j] == '?' {
				continue
			}

			if first == '?' {
				first = barcode[j]
			} else if barcode[j] != first {
				return false
			}
		}
	}
	return true
}

func day04Part2(input string) any {
	barcode := strings.Join(strings.Fields(input), "")

	for n := 1; n <= len(barcode); n++ {
		if check2(barcode, n) {
			return n
		}
	}
	return 0
}
