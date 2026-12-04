package day04

import (
	"strings"

	"github.com/jack-barr3tt/aocstuff"
	setstuff "github.com/jack-barr3tt/gostuff/set"
	slicestuff "github.com/jack-barr3tt/gostuff/slices"
)

func checkInstruction(ins, problem string) bool {
	for i := range ins {
		charset := setstuff.New[string]()

		for j := i; j < len(problem); j += len(ins) {
			charset.Add(string(problem[j]))
		}

		if charset.Size() > 2 || (charset.Size() == 2 && !charset.Has("?")) {
			return false
		}
	}

	return true
}

func totalInstructions(problems []string) int {
	return slicestuff.Reduce(func(problem string, acc int) int {
		for i := range problem {
			if checkInstruction(problem[:i+1], problem) {
				return acc + i + 1
			}
		}
		return acc
	}, problems, 0)
}

func part1(input string) any {
	problems := strings.Split(input, "\n")

	return totalInstructions(problems)
}

func part2(input string) any {
	problem := strings.Replace(input, "\n", "", -1)

	return totalInstructions([]string{problem})
}

func init() {
	aocstuff.MustRegister(4, aocstuff.Solver{Part1: part1, Part2: part2})
}
