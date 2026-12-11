package aoc2026

import (
	"math"
	"slices"
	"strconv"
	"strings"
)

func day8Part1(data []string) string {
	seed := strings.Split(data[0], " ")[1]
	start, _ := strconv.Atoi(strings.Split(data[1], " ")[2])
	length, _ := strconv.Atoi(strings.Split(data[2], " ")[2])
	for i := 1; len(seed) < start+length; i++ {
		part := []byte(seed[(i-1):(i+i-1)])
		slices.Reverse(part)
		seed = seed + string(part)
	}
	return seed[start-1 : start+length-1]
}

func day8Part2(data []string) string {
	seed := strings.Split(data[0], " ")[1]
	start, _ := strconv.Atoi(strings.Split(data[1], " ")[2])
	start += 100000000000000
	length, _ := strconv.Atoi(strings.Split(data[2], " ")[2])
	var ans strings.Builder
	for i:=range length {
		ans.WriteString(string(seed[seedIdx(seed, start-1+i)]))
	}
	return ans.String()
}

func seedIdx(seed string, idx int) int {
	for idx >= len(seed) {
		idx = prevIdx(seed, idx)
	}
	return idx
}

func prevIdx(seed string, idx int) int {
	if idx < len(seed) {
		return idx
	}
	stepNum := getStepNum(seed, idx)
	prevStepLength := stepLength(seed, stepNum-1)
	offset := idx - prevStepLength
	return 2 * stepNum - 2 - offset
}

func getStepNum(seed string, idx int) int {
	if idx < len(seed) {
		return 0
	}
	return triNum(idx - len(seed) + 1)
}

func triNum(n int) int {
	i := math.Floor((math.Sqrt(float64(2*n))))
	if i*(i+1)/2 < float64(n) {
		return int(i) + 1
	}
	return int(i)
}

func stepLength(seed string, stepNum int) int {
	return len(seed) + stepNum*(stepNum+1) /2
}

