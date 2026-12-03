package day02

import (
	"github.com/jack-barr3tt/aocstuff"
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

func locations() map[rune]int {
	locs := map[rune]int{}
	for i, c := range sequence {
		locs[c] = i
	}
	return locs
}

func part1(input string) any {
	locs := locations()
	total := 0
	curr := 'r'
	for _, c := range input {
		cost := costBetween(curr, c, locs)
		total += cost
		curr = c
	}
	return total
}

func part2(input string) any {
	locs := locations()
	curr := 'r'
	total := 0
	freq := slicestuff.Frequency([]byte(input))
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
		total += maxCost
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
	return total
}

var solver = aocstuff.Solver{Part1: part1, Part2: part2}

func init() { aocstuff.MustRegister(2, solver) }
