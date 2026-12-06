package day05

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/jack-barr3tt/aocstuff"
	mapstuff "github.com/jack-barr3tt/gostuff/maps"
	slicestuff "github.com/jack-barr3tt/gostuff/slices"
	stringstuff "github.com/jack-barr3tt/gostuff/strings"
)

var numKey = regexp.MustCompile(`\[(\d)\]`)
var multiplyKey = regexp.MustCompile(`\[\*(\d)\]`)
var divideKey = regexp.MustCompile(`\[\/(\d)\]`)
var replaceKey = regexp.MustCompile(`\[(\d)\->(\d)\]`)
var octKey = regexp.MustCompile(`\[oct\]`)
var backspaceKey = regexp.MustCompile(`\[bksp\]`)

var keyExprs = []regexp.Regexp{*numKey, *multiplyKey, *divideKey, *replaceKey, *octKey, *backspaceKey}

type KeyName int

const (
	NumKey       KeyName = 0
	MultiplyKey  KeyName = 1
	DivideKey    KeyName = 2
	ReplaceKey   KeyName = 3
	OctKey       KeyName = 4
	BackspaceKey KeyName = 5
)

type Key struct {
	name KeyName
	data [2]int
}

func parseKeys(input string) []Key {
	keys := []Key{}

	for _, part := range strings.Split(input, " ") {
		exprIdx := slicestuff.FindIndex(func(expr regexp.Regexp) bool {
			return expr.MatchString(part)
		}, keyExprs)

		nums := stringstuff.GetNums(part)
		var data [2]int
		copy(data[:], nums)

		keys = append(keys, Key{
			name: KeyName(exprIdx),
			data: data,
		})
	}

	return keys
}

func evalKeys(keys []Key) int {
	i := 0

	for _, key := range keys {
		iString := strconv.Itoa(i)

		newI := i

		switch key.name {
		case NumKey:
			{
				if i == 0 {
					newI = key.data[0]
				} else {
					newI, _ = strconv.Atoi(iString + strconv.Itoa(key.data[0]))
				}
			}
		case MultiplyKey:
			{
				newI *= key.data[0]
			}
		case DivideKey:
			{
				newI /= key.data[0]
			}
		case ReplaceKey:
			{
				newI, _ = strconv.Atoi(strings.Replace(iString, strconv.Itoa(key.data[0]), strconv.Itoa(key.data[1]), -1))
			}
		case OctKey:
			{
				newI, _ = strconv.Atoi(strconv.FormatInt(int64(i), 8))
			}
		case BackspaceKey:
			{
				newI, _ = strconv.Atoi(iString[:len(iString)-1])
			}
		}

		if len(strconv.Itoa(newI)) <= 4 {
			i = newI
		}
	}

	return i
}

func valuesFromPresses(keys, curr []Key, shortest map[int][]Key, limit int) {
	if len(curr) > limit && limit != -1 {
		return
	}

	result := evalKeys(curr)

	if _, ok := shortest[result]; ok && (limit == -1 || len(curr) >= len(shortest[result])) {
		return
	}

	shortest[result] = curr

	for _, key := range keys {
		valuesFromPresses(keys, append(curr, key), shortest, limit)
	}
}

func part1(input string) any {
	keys := parseKeys(input)

	shortest := make(map[int][]Key)

	valuesFromPresses(keys, []Key{}, shortest, 3)

	return slicestuff.Sum(mapstuff.Keys(shortest))
}

func part2(input string) any {
	keys := parseKeys(input)

	shortest := make(map[int][]Key)

	valuesFromPresses(keys, []Key{}, shortest, -1)

	return slicestuff.Sum(mapstuff.Keys(shortest))
}

func init() {
	aocstuff.MustRegister(5, aocstuff.Solver{Part1: part1, Part2: part2})
}
