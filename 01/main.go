package main

import (
	"fmt"
	"os"
	"sort"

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

func main() {
	data, _ := os.ReadFile("input.txt")
	input := string(data)
	fmt.Println(part1(input))
	fmt.Println(part2(input))
}
