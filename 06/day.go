package day06

import (
	"math"
	"slices"
	"strings"

	"github.com/jack-barr3tt/aocstuff"
	graphstuff "github.com/jack-barr3tt/gostuff/graphs"
	setstuff "github.com/jack-barr3tt/gostuff/set"
	slicestuff "github.com/jack-barr3tt/gostuff/slices"
)

type transform struct {
	A, B   float64
	C, D   float64
	TX, TY float64
}

func buildGraph(input string) graphstuff.Graph {
	g := graphstuff.NewEmptyGraph()

	for _, line := range strings.Split(input, "\n") {
		parts := strings.Split(line, "-")
		g.AddNode(parts[0], slicestuff.Map(func(node string) graphstuff.Edge {
			g.AddNode(node, []graphstuff.Edge{{Node: parts[0], Cost: 1}})
			return graphstuff.Edge{
				Node: node,
				Cost: 1,
			}
		}, strings.Split(parts[1], ",")))
	}

	return g
}

func getCorners(g graphstuff.Graph, seen setstuff.Set[string]) []string {
	return slicestuff.Filter(func(node string) bool {
		return !seen.Has(node) && len(slicestuff.Filter(func(edge graphstuff.Edge) bool {
			return !seen.Has(edge.Node)
		}, g.GetEdges(node))) <= 2
	}, g.GetNodes())
}

func getOrderedCorners(g graphstuff.Graph) ([]string, int) {
	seen := setstuff.New[string]()
	orderedCorners := []string{}

	iterations := 0
	for corners := getCorners(g, seen); len(corners) > 0; corners = getCorners(g, seen) {
		seen.Add(corners...)
		orderedCorners = append(orderedCorners, corners...)
		iterations++
	}

	return orderedCorners, iterations
}

func findInGrid(grid [][]string, x string) []int {
	for i, _ := range grid {
		for j, _ := range grid[i] {
			if grid[i][j] == x {
				return []int{i, j}
			}
		}
	}
	return []int{}
}

// adapted from kabsch algorithm
func findTransform(originals, targets [][]int) transform {
	var px, py, qx, qy float64

	for i := 0; i < 3; i++ {
		px += float64(originals[i][0])
		py += float64(originals[i][1])
		qx += float64(targets[i][0])
		qy += float64(targets[i][1])
	}

	px /= 3
	py /= 3
	qx /= 3
	qy /= 3

	var dot, cross, dotR, crossR float64

	for i := 0; i < 3; i++ {
		x := float64(originals[i][0]) - px
		y := float64(originals[i][1]) - py
		u := float64(targets[i][0]) - qx
		v := float64(targets[i][1]) - qy

		dot += x*u + y*v
		cross += x*v - y*u
		dotR += x*u - y*v
		crossR += x*v + y*u
	}

	reflect := dotR*dotR+crossR*crossR > dot*dot+cross*cross
	a, b := dot, cross
	if reflect {
		a, b = dotR, crossR
	}
	angle := math.Atan2(b, a)
	c := math.Cos(angle)
	s := math.Sin(angle)

	if reflect {
		return transform{
			A: c, B: s,
			C: s, D: -c,
			TX: qx - (c*px + s*py),
			TY: qy - (s*px - c*py),
		}
	}
	return transform{
		A: c, B: -s,
		C: s, D: c,
		TX: qx - (c*px - s*py),
		TY: qy - (s*px + c*py),
	}
}

func applyTransform(point []int, transform transform) []int {
	return []int{
		int(transform.A*float64(point[0]) + transform.B*float64(point[1]) + transform.TX),
		int(transform.C*float64(point[0]) + transform.D*float64(point[1]) + transform.TY),
	}
}

func part1(input string) any {
	corners, _ := getOrderedCorners(buildGraph(input))

	return corners[len(corners)-1]
}

func part2(input string) any {
	g := buildGraph(input)
	corners, width := getOrderedCorners(g)

	type cornerPath struct {
		i    int
		path []string
	}

	paths := []cornerPath{}
	for i := range 3 {
		path, _ := g.ShortestPath(corners[0], corners[i+1], func(n graphstuff.Node) int { return 1 })
		paths = append(paths, cornerPath{i + 1, path})
	}
	slices.SortFunc(paths, func(a, b cornerPath) int { return len(a.path) - len(b.path) })

	a := 0
	b := paths[0].i
	c := paths[1].i
	d := paths[2].i

	grid := [][]string{}
	for range width {
		row := []string{}
		for range width {
			row = append(row, "")
		}
		grid = append(grid, row)
	}

	// populate top and bottom row
	grid[0], _ = g.ShortestPath(corners[a], corners[b], func(n graphstuff.Node) int { return 1 })
	grid[width-1], _ = g.ShortestPath(corners[c], corners[d], func(n graphstuff.Node) int { return 1 })

	// populate inbetween
	for i := range width {
		path, _ := g.ShortestPath(grid[0][i], grid[width-1][i], func(n graphstuff.Node) int { return 1 })
		for j := range path {
			grid[j][i] = path[j]
		}
	}

	knownPointNames := []string{"1", "2", "3"}
	knownPointLocs := [][]int{{47, 30}, {29, 59}, {56, 35}}

	t := findTransform(slicestuff.Map(func(name string) []int {
		return findInGrid(grid, name)
	}, knownPointNames), knownPointLocs)

	return applyTransform(findInGrid(grid, "2026"), t)
}

func init() {
	aocstuff.MustRegister(6, aocstuff.Solver{Part1: part1, Part2: part2})
}
