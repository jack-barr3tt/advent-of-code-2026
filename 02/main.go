package main

import (
	"fmt"
	"os"

	slicestuff "github.com/jack-barr3tt/gostuff/slices"
)

var sequence = []rune{'r', 'o', 'y', 'g', 'b', 'v'}

func costBetween(curr, target rune, locs map[rune]int) int {
	cost := (locs[target] - locs[curr] + len(sequence)) % len(sequence)

	if cost == 0 {
		return len(sequence)
	}

	return cost
}

func main() {
	data, _ := os.ReadFile("input.txt")

	locs := map[rune]int{}
	for i, c := range sequence {
		locs[c] = i
	}

	part1 := 0
	curr := 'r'

	for _, c := range string(data) {
		cost := costBetween(curr, c, locs)

		part1 += cost
		curr = c
	}

	fmt.Println(part1)

	curr = 'r'
	part2 := 0

	freq := slicestuff.Frequency(data)

	for {
		maxCost := 0
		maxChar := ' '

		for _, c := range sequence {
			cost := costBetween(curr, c, locs)
			if freq[byte(c)] > 0 && cost > maxCost {
				maxCost = cost
				maxChar = c
			}
		}

		curr = maxChar
		part2 += maxCost
		freq[byte(curr)]--

		found := false
		for _, f := range freq {
			if f > 0 {
				found = true
				break
			}
		}

		if !found {
			break
		}
	}

	fmt.Println(part2)
}
