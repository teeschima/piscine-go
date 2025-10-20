package main

import (
	"os"

	"github.com/01-edu/z01"
)

func printStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}

func isEven(nbr int) bool {
	if nbr%2 == 0 {
		return true
	} else {
		return false
	}
}

func main() {
	if len(os.Args) > 1 {
		if isEven(len(os.Args[1])) {
			printStr("The number of characters is even")
		} else {
			printStr("The number of characters is odd")
		}
	}
}
