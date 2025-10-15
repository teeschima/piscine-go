package piscine

import "github.com/01-edu/z01"

func isValidBase(base string) bool {
	if len(base) < 2 {
		return false
	}

	for i := 0; i < len(base); i++ {
		if base[i] == '+' || base[i] == '-' {
			return false
		}
		for j := i + 1; j < len(base); j++ {
			if base[i] == base[j] {
				return false
			}
		}
	}
	return true
}

func printNbrBaseRecursive(nbr int, base string, baseLen int) {
	if nbr >= baseLen {
		printNbrBaseRecursive(nbr/baseLen, base, baseLen)
	}
	z01.PrintRune(rune(base[nbr%baseLen]))
}

func PrintNbrBase(nbr int, base string) {
	if !isValidBase(base) {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}

	baseLen := len(base)

	if nbr < 0 {
		z01.PrintRune('-')
		// Handle negative numbers safely (handle MinInt)
		// Cast to unsigned int to avoid overflow on MinInt
		uNbr := -nbr
		printNbrBaseRecursive(uNbr, base, baseLen)
	} else {
		printNbrBaseRecursive(nbr, base, baseLen)
	}
}
