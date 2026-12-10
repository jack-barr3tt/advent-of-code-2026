package main

import (
	"os"

	_ "github.com/jack-barr3tt/advent-of-code-2026/01"
	_ "github.com/jack-barr3tt/advent-of-code-2026/02"
	_ "github.com/jack-barr3tt/advent-of-code-2026/03"
	_ "github.com/jack-barr3tt/advent-of-code-2026/04"
	_ "github.com/jack-barr3tt/advent-of-code-2026/05"
	_ "github.com/jack-barr3tt/advent-of-code-2026/06"
	"github.com/jack-barr3tt/aocstuff"
)

func main() {
	os.Exit(aocstuff.Run(aocstuff.Config{Year: 2026}, os.Args[1:]))
}
