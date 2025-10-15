package main

import (
	"os"
	"sort"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:] // exclude program name

	sort.Strings(args) // sort in ASCII order

	for _, arg := range args {
		for _, r := range arg {
			z01.PrintRune(r)
		}
		z01.PrintRune('\n')
	}
}
