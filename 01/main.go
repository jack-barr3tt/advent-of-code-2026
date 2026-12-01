package main

import (
	"fmt"
	"os"
	"sort"

	mapstuff "github.com/jack-barr3tt/gostuff/maps"
	slicestuff "github.com/jack-barr3tt/gostuff/slices"
	stringstuff "github.com/jack-barr3tt/gostuff/strings"
)

func main() {
	data, _ := os.ReadFile("input.txt")

	nums := stringstuff.GetNums(string(data))

	counts := mapstuff.Map(func(num int, count int) []int {
		return []int{num, count}
	}, slicestuff.Frequency(nums))

	sort.Slice(counts, func(i, j int) bool {
		return counts[i][1] > counts[j][1]
	})

	part1 := slicestuff.Reduce(func(curr []int, acc int) int {
		return acc * curr[0]
	}, counts[:3], 1)

	fmt.Println(part1)

	part2 := slicestuff.Reduce(func(curr []int, acc int) int {
		return acc * curr[0]
	}, counts[len(counts)-3:], 1)

	fmt.Println(part2)
}
