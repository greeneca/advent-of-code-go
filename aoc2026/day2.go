package aoc2026

import (
	"strconv"
	"strings"
)

func day2Part1(data []string) string {
	programString := strings.TrimSpace(data[0])
	program := strings.Split(programString, "")
	distance := 0
	position := "r"
	for _, instruction := range program {
		hop := getHop(position, instruction)
		distance += hop
		position = instruction
	}

	return "" + strconv.Itoa(distance)
}

func day2Part2(data []string) string {
	programString := strings.TrimSpace(data[0])
	program := strings.Split(programString, "")
	distance := 0
	position := "r"
	programMap := map[string]int{}
	for _, instruction := range program {
		programMap[instruction] = programMap[instruction] + 1
	}
	for range program {
		hop, updatedProgramMap, newPosition := getLargestHop(programMap, position)
		distance += hop
		programMap = updatedProgramMap
		position = newPosition
	}
	return "" + strconv.Itoa(distance)
}

func getHop(position string, instruction string) int {
	distanceMap := map[string]int{
		"r": 0,
		"o": 1,
		"y": 2,
		"g": 3,
		"b": 4,
		"v": 5,
	}
	hop := distanceMap[instruction] - distanceMap[position]
	if hop <= 0 {
		hop += 6
	}
	return hop
}

func getLargestHop(programMap map[string]int, position string) (int, map[string]int, string) {
	largest := ""
	hopDistance := 0
	for instruction, count := range programMap {
		if count <= 0 {
			continue
		}
		hop := getHop(position, instruction)
		if hop > hopDistance {
			largest = instruction
			hopDistance = hop
		}
	}
	programMap[largest] = programMap[largest] - 1
	return hopDistance, programMap, largest
}
