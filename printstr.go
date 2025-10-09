package piscine

import "github.com/01-edu/z01"

// PrintStr prints each character of a string one by one
func PrintStr(s string) {
	for _, char := range s {
		z01.PrintRune(char)
	}
}
