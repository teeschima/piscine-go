package main

import (
	"os"
)

// stringToInt converts a string to int without strconv
// returns -1 if invalid
func stringToInt(s string) int {
	n := 0
	if len(s) == 0 {
		return -1
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return -1
		}
		n = n*10 + int(r-'0')
	}
	return n
}

func main() {
	args := os.Args[1:]
upper:
}
