package aoc2026

func GetProblems() map[string]func([]string) string {
	return map[string]func([]string) string{
		"day1Part1": day1Part1,
		"day1Part2": day1Part2,
	// Add more days
	}
}
