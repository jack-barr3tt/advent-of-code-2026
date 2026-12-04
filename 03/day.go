package day03

import (
	"fmt"
	"sort"
	"strings"

	"github.com/jack-barr3tt/aocstuff"
	mazestuff "github.com/jack-barr3tt/gostuff/maze"
	setstuff "github.com/jack-barr3tt/gostuff/set"
	slicestuff "github.com/jack-barr3tt/gostuff/slices"
	typestuff "github.com/jack-barr3tt/gostuff/types"
)

func pointsKey(points []typestuff.Point) string {
	sort.SliceStable(points, func(i, j int) bool {
		return points[i][0] < points[j][0] || (points[i][0] == points[j][0] && points[i][1] < points[j][1])
	})

	return strings.Join(slicestuff.Map(func(point typestuff.Point) string {
		return fmt.Sprintf("%d,%d", point[0], point[1])
	}, points), "_")
}

func getSquares(maze mazestuff.Maze[rune]) [][]typestuff.Point {
	points := maze.LocateAll('#')

	seen := setstuff.New[string]()

	squares := [][]typestuff.Point{}

	for i, point := range points {
		for _, point2 := range points[i+1:] {
			dir := point.DirectionTo(point2)

			if point3, ok := maze.Move(point, dir.Rotate(90)); ok && maze.At(point3) == '#' {
				if point4, ok := maze.Move(point2, dir.Rotate(90)); ok && maze.At(point4) == '#' {
					points := []typestuff.Point{point, point2, point3, point4}
					key := pointsKey(points)

					if !seen.Has(key) {
						seen.Add(key)
						squares = append(squares, points)
					}
				}
			}
		}
	}

	return squares
}

func part1(input string) any {
	maze := mazestuff.NewMaze(input)

	squares := getSquares(maze)

	alignedSquares := slicestuff.Filter(func(square []typestuff.Point) bool {
		dir := square[0].DirectionTo(square[1]).Unit()

		return dir == typestuff.North || dir == typestuff.South || dir == typestuff.East || dir == typestuff.West
	}, squares)

	return len(alignedSquares)
}

func part2(input string) any {
	maze := mazestuff.NewMaze(input)

	squares := getSquares(maze)

	return len(squares)
}

func init() {
	aocstuff.MustRegister(3, aocstuff.Solver{Part1: part1, Part2: part2})
}
