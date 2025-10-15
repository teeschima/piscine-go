package piscine

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
	if !isValidBase(base) {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}

	baseLen := int64(len(base))
	n := int64(nbr)

	// Handle negative numbers safely
	if n < 0 {
		z01.PrintRune('-')
		// Use this trick to avoid overflow on MinInt64
		n = -n - 1
		printInBase(n/int64(baseLen), base, baseLen)
		z01.PrintRune(rune(base[(n%baseLen)+1]))
		return
	}

	printInBase(n, base, baseLen)
}

func printInBase(n int64, base string, baseLen int64) {
	if n >= baseLen {
		printInBase(n/baseLen, base, baseLen)
	}
	z01.PrintRune(rune(base[n%baseLen]))
}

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
