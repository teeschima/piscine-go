package main

import (
	"os"

	"github.com/01-edu/z01"
)

type boolean int

const (
	no  boolean = 0
	yes boolean = 1
)

const (
	EvenMsg = "I have an even number of arguments"
	OddMsg  = "I have an odd number of arguments"
)

func printStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}

func even(nbr int) boolean {
	if nbr%2 == 0 {
		return yes
	}
	return no
}

func isEven(nbr int) boolean {
	if even(nbr) == yes {
		return yes
	} else {
		return no
	}
}

func main() {
	argCount := len(os.Args) - 1 // exclude the program name itself
	if isEven(argCount) == yes {
		printStr(EvenMsg)
	} else {
		printStr(OddMsg)
	}
}
