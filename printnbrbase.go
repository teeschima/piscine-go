package piscine

import (
	"math"

	"github.com/01-edu/z01"
)

func PrintNbrBase(nbr int, base string) {
	if !isValidBase(base) {
		printString("NV")
		return
	}

	baseLen := len(base)

	if nbr < 0 {
		z01.PrintRune('-')
		if nbr == math.MinInt {
			printNbrBaseRec64(int64(nbr)*-1, base, baseLen)
			return
		}
		nbr = -nbr
	}

	printNbrBaseRec(nbr, base, baseLen)
}

func isValidBase(base string) bool {
	if len(base) < 2 {
		return false
	}

	chars := make(map[rune]bool)
	for _, c := range base {
		if c == '+' || c == '-' {
			return false
		}
		if chars[c] {
			return false
		}
		chars[c] = true
	}
	return true
}

func printNbrBaseRec(nbr int, base string, baseLen int) {
	if nbr >= baseLen {
		printNbrBaseRec(nbr/baseLen, base, baseLen)
	}
	z01.PrintRune(rune(base[nbr%baseLen]))
}

func printNbrBaseRec64(nbr int64, base string, baseLen int) {
	if nbr >= int64(baseLen) {
		printNbrBaseRec64(nbr/int64(baseLen), base, baseLen)
	}
	z01.PrintRune(rune(base[nbr%int64(baseLen)]))
}

func printString(s string) {
	for _, c := range s {
		z01.PrintRune(c)
	}
}
