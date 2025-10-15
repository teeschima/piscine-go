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

func swap(arr []string, i, j int) {
	temp := arr[i]
	arr[i] = arr[j]
	arr[j] = temp
}

func less(a, b string) bool {
	// Compare two strings in ASCII order
	minLen := len(a)
	if len(b) < minLen {
		minLen = len(b)
	}
	for i := 0; i < minLen; i++ {
		if a[i] < b[i] {
			return true
		} else if a[i] > b[i] {
			return false
		}
	}
	return len(a) < len(b)
}

func sortArgs(args []string) {
	// Simple bubble sort for educational purposes
	n := len(args)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-1-i; j++ {
			if !less(args[j], args[j+1]) {
				swap(args, j, j+1)
			}
		}
	}
}

func main() {
	args := os.Args[1:]
	sortArgs(args)
	f
