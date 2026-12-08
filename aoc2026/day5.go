package aoc2026

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

func day5Part1(data []string) string {
	ops := strings.Split(data[0], " ")
	stack := [][]string{}
	memory := map[int][]string{}
	empty := []string{}
	stack = append(stack, empty)
	for len(stack) > 0 {
		next := stack[0]
		stack = stack[1:]
		nextVal := compute(next)
		if _, ok := memory[nextVal]; !ok {
			memory[nextVal] = next
		}
		if len(next) < 3 {
			for _, op := range ops {
				stack = append(stack, append(next, op))
			}
		}
	}
	total := 0
	for val := range memory {
		total += val
	}
	return "" + strconv.Itoa(total)
}

func day5Part2(data []string) string {
	ops := strings.Split(data[0], " ")
	stack := [][]string{}
	memory := map[int][]string{}
	empty := []string{}
	stack = append(stack, empty)
	for len(stack) > 0 {
		next := stack[0]
		stack = stack[1:]
		nextVal := compute(next)
		if nextVal >= 10000 {
			continue
		}
		if _, ok := memory[nextVal]; !ok {
			memory[nextVal] = next
			for _, op := range ops {
				newOpList := make([]string, len(next)+1)
				copy(newOpList, next)
				newOpList = append(newOpList, op)
				stack = append(stack, newOpList)
			}
		}
	}
	total := 0
	for val := range memory {
		total += val
	}
	return "" + strconv.Itoa(total)
}

func compute(ops []string) int {
	val := 0
	catPat := regexp.MustCompile(`\[([0-9])\]`)
	multPat := regexp.MustCompile(`\[\*([0-9])\]`)
	divPat := regexp.MustCompile(`\[/([0-9])\]`)
	replacePat := regexp.MustCompile(`\[([0-9])->([0-9])\]`)
	for _, op := range ops {
		if catPat.MatchString(op){
			valStr := strconv.Itoa(val)
			catStr := string(catPat.FindStringSubmatch(op)[1])
			val, _ = strconv.Atoi(valStr+catStr)
		} else if multPat.MatchString(op){
			multier, _ := strconv.Atoi(string(multPat.FindStringSubmatch(op)[1]))
			val = val * multier
		} else if divPat.MatchString(op){
			divisor, _ := strconv.Atoi(string(divPat.FindStringSubmatch(op)[1]))
			val = val / divisor
		} else if replacePat.MatchString(op){
			parts := replacePat.FindStringSubmatch(op)
			valStr := strings.ReplaceAll(strconv.Itoa(val), string(parts[1]), string(parts[2]))
			val, _ = strconv.Atoi(valStr)
		} else if op == "[oct]" {
			val, _ = strconv.Atoi(fmt.Sprintf("%o", val))
		} else if op == "[bksp]" {
			valStr := strconv.Itoa(val)
			if len(valStr) > 1 {
				valStr = valStr[:len(valStr)-1]
			} else {
				valStr = "0"
			}
			val, _ = strconv.Atoi(valStr)
		}
	}
	return val
}
