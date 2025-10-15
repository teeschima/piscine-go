package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	// Get the program name from os.Args[0]
	programName := os.Args[0]

	// Extract only the executable name without any path
	// Find last '/' and slice after it
	lastSlash := -1
	for i, r := range programName {
		if r == '/' {
			lastSlash = i
		}
	}
	if lastSlash
