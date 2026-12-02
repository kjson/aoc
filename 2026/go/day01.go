package main

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
	"strings"
)

func day01Part1(input string) any {
	counts := make(map[int]int)
	for _, s := range strings.Fields(input) {
		n, err := strconv.Atoi(s)
		if err != nil {
			return err
		}
		counts[n]++
	}

	keys := slices.Collect(maps.Keys(counts))
	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Or(cmp.Compare(counts[b], counts[a]), cmp.Compare(a, b))
	})

	result := 1
	for _, k := range keys[:min(3, len(keys))] {
		result *= k
	}
	return result
}

func day01Part2(input string) any {
	counts := make(map[int]int)
	for _, s := range strings.Fields(input) {
		n, err := strconv.Atoi(s)
		if err != nil {
			return err
		}
		counts[n]++
	}

	keys := slices.Collect(maps.Keys(counts))
	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Or(cmp.Compare(counts[b], counts[a]), cmp.Compare(a, b))
	})

	result := 1
	for _, k := range keys[max(0, len(keys)-3):] {
		result *= k
	}

	return result

}
