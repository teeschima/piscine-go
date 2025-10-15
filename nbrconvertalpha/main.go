package main

import (
	"os"
	"strconv"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]
	upper := false

	if len(args) > 0 && args[0] == "--upper" {
		upper = true
		args = args[1:]
	}

	for _, arg := range args {
		n, err := strconv.Atoi(arg)
		if err != nil || n < 1 || n > 26 {
			// Invalid input or out of alphabet range: print space
			z01.PrintRune(' ')
			continue
		}

		var r rune
		if upper {
			r = rune('A' + n - 1)
		} else {
			r = rune('a' + n - 1)
		}
		z01.PrintRune(r)
	}
}
