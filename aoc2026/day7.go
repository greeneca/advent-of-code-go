package aoc2026

import (
	"math"
	"regexp"
	"strconv"
)

type position struct {
	mode string
	x int
	y int
	a string
	b string
}

func (p position) String() string {
	return "mode: " + p.mode + " x: " + strconv.Itoa(p.x) + " y: " + strconv.Itoa(p.y) + " a: " + p.a + " b: " + p.b
}

func day7Part1(data []string) string {
	points := getPositions(data)
	position := getPosition(points, "SHOVEL")
	return "" + strconv.Itoa(position.x) + "," + strconv.Itoa(position.y)
}

func day7Part2(data []string) string {
	points := getPositions(data)
	betweens := []string{}
	for id, pos := range points {
		if pos.mode == "between" {
			betweens = append(betweens, id)
		}
	}
	for _, cross_a := range betweens {
		for _, cross_b := range betweens {
			if cross_a == cross_b {
				continue
			}
			line_a := []position{getPosition(points, points[cross_a].a), getPosition(points, points[cross_a].b)}
			line_b := []position{getPosition(points, points[cross_b].a), getPosition(points, points[cross_b].b)}
			if isX(line_a[0].x, line_a[0].y, line_a[1].x, line_a[1].y, line_b[0].x, line_b[0].y, line_b[1].x, line_b[1].y) {
				x_inter, y_inter := getIntersection(line_a[0].x, line_a[0].y, line_a[1].x, line_a[1].y, line_b[0].x, line_b[0].y, line_b[1].x, line_b[1].y)
				return "" + strconv.Itoa(x_inter) + "," + strconv.Itoa(y_inter)
			}
		}
	}
	return ""
}

func getIntersection(ax1, ay1, ax2, ay2, bx1, by1, bx2, by2 int) (int, int) {
	xdiff := []int{ax1 - ax2, bx1 - bx2}
	ydiff := []int{ay1 - ay2, by1 - by2}

	det := func(a, b, c, d int) int {
		return a*d - b*c
	}
	dev := det(xdiff[0], xdiff[1], ydiff[0], ydiff[1])
	if dev == 0 {
		return 0, 0
	}

	detA := det(ax1, ay1, ax2, ay2)
	detB := det(bx1, by1, bx2, by2)

	x := det(detA, detB, xdiff[0], xdiff[1]) / dev
	y := det(detA, detB, ydiff[0], ydiff[1]) / dev
	return x, y
}

func isX(ax1, ay1, ax2, ay2, bx1, by1, bx2, by2 int) bool {
	a_slope := float64(ay2-ay1) / float64(ax2-ax1)
	b_slope := float64(by2-by1) / float64(bx2-bx1)

	if (ax1 == bx1 || ax1 == bx2) && (ax2 == bx1 || ax2 == bx2) {
		if (ay1 == by1 || ay1 == by2) && (ay2 == by1 || ay2 == by2) {
			if !math.IsNaN(a_slope) && !math.IsNaN(b_slope) && a_slope == b_slope && isEqual(a_slope, 1.00) {
				println("slope_a: " + strconv.FormatFloat(a_slope, 'f', 2, 64) + " slope_b: " + strconv.FormatFloat(b_slope, 'f', 2, 64))
				return true
			}
		}
	}
	return false
}

func isEqual(a, b float64) bool {
	return math.Abs(a-b) < 0.01
}

func getPositions(data []string) map[string]position {
	points := map[string]position{}

	atPat := regexp.MustCompile(`([A-Z]+) is at (\d+),(\d+)`)
	betweenPat := regexp.MustCompile(`([A-Z]+) is between ([A-Z]+) and ([A-Z]+)`)
	offsetPat := regexp.MustCompile(`([A-Z]+) is ([+|-]\d+),([+|-]\d+) from ([A-Z]+)`)
	for _, line := range data {
		if atPat.MatchString(line) {
			matches := atPat.FindStringSubmatch(line)
			id := matches[1]
			x, _ := strconv.Atoi(matches[2])
			y, _ := strconv.Atoi(matches[3])
			points[id] = position{
				mode: "at",
				x: x,
				y: y,
			}
		} else if betweenPat.MatchString(line) {
			matches := betweenPat.FindStringSubmatch(line)
			id := matches[1]
			a := matches[2]
			b := matches[3]
			points[id] = position{
				mode: "between",
				a: a,
				b: b,
			}
		} else if offsetPat.MatchString(line) {
			matches := offsetPat.FindStringSubmatch(line)
			id := matches[1]
			xOffset, _ := strconv.Atoi(matches[2])
			yOffset, _ := strconv.Atoi(matches[3])
			fromId := matches[4]
			points[id] = position{
				mode: "offset",
				x: xOffset,
				y: yOffset,
				a: fromId,
			}
		}
	}
	return points
}

func getPosition(points map[string]position, id string) position {
	pos := points[id]
	switch pos.mode {
	case "at":
		return pos
	case "between":
		aPos := getPosition(points, pos.a)
		bPos := getPosition(points, pos.b)
		new := position{
			mode: "at",
			x: (aPos.x + bPos.x) / 2,
			y: (aPos.y + bPos.y) / 2,
			a: pos.a,
			b: pos.b,
		}
		points[id] = new
		return new
	case "offset":
		fromPos := getPosition(points, pos.a)
		new := position{
			mode: "at",
			x: fromPos.x + pos.x,
			y: fromPos.y + pos.y,
		}
		points[id] = new
		return new
	}
	return position{}
}
