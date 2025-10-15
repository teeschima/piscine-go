package piscine

import "github.com/01-edu/z01"

func isValidBase(base string) bool {
	if len(base) < 2 {
		return false
	}
	seen := make(map[rune]bool)
	for _, ch := range base {
		if ch == '+' || ch == '-' {
			return false
		}
		if seen[ch] {
			return false
		}
		seen[ch] = true
	}
	return true
}

func printNbrBaseRec(nbr int, base string, baseLen int) {
	if nbr >= baseLen {
		printNbrBaseRec(nbr/baseLen, base, baseLen)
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
		// To avoid overflow on MinInt, convert to positive carefully
		if nbr == -nbr { // nbr == MinInt (overflow case)
			// Use int64 for safe negation or handle differently
			// but Go int negation of MinInt is tricky; let's use int64 for safety:
			var nb int64 = int64(nbr)
			nb = -nb
			printNbrBaseRec(int(nb), base, baseLen)
			return
		}
		nbr = -nbr
	}
	printNbrBaseRec(nbr, base, baseLen)
}
