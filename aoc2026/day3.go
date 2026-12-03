package aoc2026

import "strconv"

func day3Part1(data []string) string {
	mapArr := [][]string{}
	for _, line := range data {
		if len(line) == 0 {
			continue
		}
		row := []string{}
		for _, char := range line {
			row = append(row, string(char))
		}
		mapArr = append(mapArr, row)
	}
	count := 0
	width := len(mapArr[0])
	height := len(mapArr)
	for y, row := range mapArr {
		for x, char := range row {
			if char == "#" {
				maxSize := min(width-x, height-y)
				for i := 1; i < maxSize; i++ {
					if mapArr[y+i][x] == "." {
						continue
					}
					if mapArr[y+i][x+i] == "." {
						continue
					}
					if mapArr[y][x+i] == "." {
						continue
					}
					count++
				}
			}
		}
	}
	return "" + strconv.Itoa(count)
}

func day3Part2(data []string) string {
	mapArr := [][]string{}
	for _, line := range data {
		if len(line) == 0 {
			continue
		}
		row := []string{}
		for _, char := range line {
			row = append(row, string(char))
		}
		mapArr = append(mapArr, row)
	}
	count := 0
	width := len(mapArr[0])
	height := len(mapArr)
	operations := []func(int, int, int, int) (int, int){
		func(x, y, i, j int) (int, int) { return x + (i - j), y + j },
		func(x, y, i, j int) (int, int) { return x - j, y + (i-j) },
		func(x, y, i, j int) (int, int) { return x + (i-(j*2)), y + i },
	}
	for y, row := range mapArr {
		for x, char := range row {
			if char == "#" {
				maxSize := min(width, height)
				for i := 1; i < maxSize; i++ {
					for j := 0; j < i; j++ {
						isSquare := true
						for _, op := range operations {
							newX, newY := op(x, y, i, j)
							if newX >= width || newY >= height || newX < 0 || newY < 0 {
								isSquare = false
								break
							}
							if mapArr[newY][newX] == "." {
								isSquare = false
								break
							}
						}
						if isSquare {
							count++
						}
					}
				}
			}
		}
	}
	return "" + strconv.Itoa(count)
}
