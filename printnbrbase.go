package piscine

import "github.com/01-edu/z01"

// isValidBase checks the validity of base string.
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

// Recursive print function with non-negative nbr
func printNbrBaseRecursive(nbr int64, base string, baseLen int64) {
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

	baseLen := int64(len(base))

	// Special case for 0
	if nbr == 0 {
		z01.PrintRune(rune(base[0]))
		return
	}

	// Convert to int64 to handle MinInt correctly
	n := int64(nbr)

	// Handle negative sign
	if n < 0 {
		z01.PrintRune('-')
		n = -n
	}

	printNbrBaseRecursive(n, base, baseLen)
}
