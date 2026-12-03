package day01

import (
	"sort"

	"github.com/jack-barr3tt/aocstuff"
	mapstuff "github.com/jack-barr3tt/gostuff/maps"
	slicestuff "github.com/jack-barr3tt/gostuff/slices"
	stringstuff "github.com/jack-barr3tt/gostuff/strings"
)

func part1(input string) any {
	counts := ranked(input)
	return slicestuff.Reduce(func(curr []int, acc int) int {
		return acc * curr[0]
	}, counts[:3], 1)
}

func part2(input string) any {
	counts := ranked(input)
	return slicestuff.Reduce(func(curr []int, acc int) int {
		return acc * curr[0]
	}, counts[len(counts)-3:], 1)
}

func ranked(input string) [][]int {
	nums := stringstuff.GetNums(input)
	counts := mapstuff.Map(func(num int, count int) []int {
		return []int{num, count}
	}, slicestuff.Frequency(nums))
	sort.Slice(counts, func(i, j int) bool {
		return counts[i][1] > counts[j][1]
	})
	return counts
}

var solver = aocstuff.Solver{Part1: part1, Part2: part2}

func init() { aocstuff.MustRegister(1, solver) }
