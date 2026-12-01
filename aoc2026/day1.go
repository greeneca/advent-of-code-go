package aoc2026

import (
	"sort"
	"strconv"
)

func day1Part1(data []string) string {
	counts := make(map[string]int, 0)
	for _, line := range data {
		counts[line]++
	}
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}

	sort.SliceStable(keys, func(i, j int) bool {
		return counts[keys[i]] > counts[keys[j]]
	})

	first, _ := strconv.Atoi(keys[0])
	second, _ := strconv.Atoi(keys[1])
	third, _ := strconv.Atoi(keys[2])
	total := first * second * third

	return "" + strconv.Itoa(total)
}

func day1Part2(data []string) string {
	counts := make(map[string]int, 0)
	for _, line := range data {
		counts[line]++
	}
	keys := make([]string, 0, len(counts))
	for k := range counts {
		if len(k) > 0 {
			keys = append(keys, k)
		}
	}

	sort.SliceStable(keys, func(i, j int) bool {
		return counts[keys[i]] < counts[keys[j]]
	})

	first, _ := strconv.Atoi(keys[0])
	second, _ := strconv.Atoi(keys[1])
	third, _ := strconv.Atoi(keys[2])

	total := first * second * third

	return "" + strconv.Itoa(total)
}
