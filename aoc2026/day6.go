package aoc2026

import (
	"slices"
	"strconv"
	"strings"
)

func day6Part1(data []string) string {
	grid := map[int]map[int]bool{}
	for _, line := range data {
		if len(line) == 0 {
			continue
		}
		lineParts := strings.Split(line, "-")
		id, _ := strconv.Atoi(lineParts[0])
		connections := strings.SplitSeq(lineParts[1], ",")
		for connection := range connections {
			connectionId, _ := strconv.Atoi(connection)
			if _, ok := grid[id]; !ok {
				grid[id] = map[int]bool{}
			}
			grid[id][connectionId] = true
			if _, ok := grid[connectionId]; !ok {
				grid[connectionId] = map[int]bool{}
			}
			grid[connectionId][id] = true
		}
	}
	ids := map[int]bool{}
	for id := range grid {
		ids[id] = true
	}
	for len(ids) > 1 {
		newIds := map[int]bool{}
		for id := range ids {
			if len(grid[id])  == 4 {
				doAdd := true
				for connectionId := range grid[id] {
					if _, ok := ids[connectionId]; !ok {
						doAdd = false
						break
					}
				}
				if doAdd {
					newIds[id] = true
				}
			}
		}
		ids = newIds
	}
	for id := range ids {
		return "" + strconv.Itoa(id)
	}
	return ""
}

type point struct {
	x int
	y int
}

type pointData struct {
	originIds []int
	potentialIds []int
}

func day6Part2(data []string) string {
	connections := map[int]map[int]bool{}
	for _, line := range data {
		if len(line) == 0 {
			continue
		}
		lineParts := strings.Split(line, "-")
		id, _ := strconv.Atoi(lineParts[0])
		localConnections := strings.SplitSeq(lineParts[1], ",")
		for connection := range localConnections {
			connectionId, _ := strconv.Atoi(connection)
			if _, ok := connections[id]; !ok {
				connections[id] = map[int]bool{}
			}
			connections[id][connectionId] = true
			if _, ok := connections[connectionId]; !ok {
				connections[connectionId] = map[int]bool{}
			}
			connections[connectionId][id] = true
		}
	}
	grid := map[point]pointData{}
	pointOne := point{x: 11, y: 20}
	pointTwo := point{x: 10, y: 22}
	pointThree := point{x: 12, y: 20}
	grid[pointOne] = pointData{originIds: []int{}, potentialIds: []int{1}}
	grid[pointTwo] = pointData{originIds: []int{}, potentialIds: []int{2}}
	grid[pointThree] = pointData{originIds: []int{}, potentialIds: []int{3}}
	stack := []point{pointOne, pointTwo, pointThree}
	target_point := point{x: -1, y: -1}
	checked_points := map[point]bool{}
	for len(stack) > 0 {
		currentPoint := stack[0]
		stack = stack[1:]
		checked_points[currentPoint] = true
		currData := grid[currentPoint]
		adjacentPoints := []point{
			{currentPoint.x + 1, currentPoint.y},
			{currentPoint.x - 1, currentPoint.y},
			{currentPoint.x, currentPoint.y + 1},
			{currentPoint.x, currentPoint.y - 1},
		}
		println(" === current point: " + strconv.Itoa(currentPoint.x) + "," + strconv.Itoa(currentPoint.y))
		for _, adjacent := range adjacentPoints {
			println("        adjacent point: " + strconv.Itoa(adjacent.x) + "," + strconv.Itoa(adjacent.y))
			if _, ok := grid[adjacent]; !ok {
				grid[adjacent] = pointData{originIds: []int{}, potentialIds: []int{}}
			}
			adjData := grid[adjacent]
			toAdd := []int{}
			for _, originId := range currData.potentialIds {
				if _, ok := connections[originId]; !ok {
					continue
				}
				for connectionId := range connections[originId] {
					if !slices.Contains(currData.originIds, connectionId) {
						toAdd = append(toAdd, connectionId)
					}
				}
				adjData.originIds = append(adjData.originIds, originId)
			}
			if len(toAdd) > 0 {
				if len(adjData.potentialIds) == 0 {
					adjData.potentialIds = toAdd
				} else {
					adjData.potentialIds = intersect(adjData.potentialIds, toAdd)
				}
				println("         potential ids: " + toString(adjData.potentialIds))
				if (len(adjData.potentialIds) == 1 && adjData.potentialIds[0] == 7) {
					println(" ------------------- found target point: " + strconv.Itoa(adjacent.x) + "," + strconv.Itoa(adjacent.y))
					target_point = adjacent
					break
				}
				grid[adjacent] = adjData
				stack = append(stack, adjacent)
			}
		}

		if target_point.x != -1 && target_point.y != -1 {
			break
		}
		slices.SortFunc(stack, func(a, b point) int {
			return len(grid[a].potentialIds) - len(grid[b].potentialIds)
		})
	}
	return "" + strconv.Itoa(target_point.x) + "," + strconv.Itoa(target_point.y)
}

func toString(i []int) string {
	result := ""
	for _, val := range i {
		result += strconv.Itoa(val) + ","
	}
	return result
}

func intersect(i []int, toAdd []int) []int {
	result := []int{}
	for _, val := range i {
		if slices.Contains(toAdd, val) {
			result = append(result, val)
		}
	}
	return result
}
