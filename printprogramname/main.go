package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	// Get the full program name from os.Args[0]
	name := os.Args[0]

	// Find last slash '/' and extract only executable name
	lastSlash := -1
	for i, r := range name {
		if r == '/' {
			lastSlash = i
		}
	}
	if lastSlash != -1 {
		name = name[lastSlash+1:]
	}

	// Print the program name rune by rune
	for _, r := range name {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}
