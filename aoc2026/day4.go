package aoc2026

import (
	"strconv"
	"strings"
)

func day4Part1(data []string) string {
	total := 0
	for _, line := range data {
		if len(line) == 0 {
			continue
		}
		codes := strings.Split(line, "")
		for code_length := 1; code_length <= len(codes); code_length++ {
			pattern_failed := false
			pattern := make([]string, code_length)
			for i := 0; i < code_length; i++ {
				pattern[i] = "?"
			}
			pattern_position := 0
			for _, color := range codes {
				if color == "?" {
					pattern_position++
					if pattern_position >= code_length {
						pattern_position = 0
					}
					continue
				}
				if pattern[pattern_position] != color && pattern[pattern_position] != "?" {
					pattern_failed = true
					break
				}
				pattern[pattern_position] = color
				pattern_position++
				if pattern_position >= code_length {
					pattern_position = 0
				}
			}
			if !pattern_failed {
				total += code_length
				break
			}
		}
	}
	return "" + strconv.Itoa(total)
}

func day4Part2(data []string) string {
	line := strings.Join(data, "")
	total := 0
	codes := strings.Split(line, "")
	for code_length := 1; code_length <= len(codes); code_length++ {
		pattern_failed := false
		pattern := make([]string, code_length)
		for i := 0; i < code_length; i++ {
			pattern[i] = "?"
		}
		pattern_position := 0
		for _, color := range codes {
			if color == "?" {
				pattern_position++
				if pattern_position >= code_length {
					pattern_position = 0
				}
				continue
			}
			if pattern[pattern_position] != color && pattern[pattern_position] != "?" {
				pattern_failed = true
				break
			}
			pattern[pattern_position] = color
			pattern_position++
			if pattern_position >= code_length {
				pattern_position = 0
			}
		}
		if !pattern_failed {
			total = code_length
			break
		}
	}
	return "" + strconv.Itoa(total)
}
