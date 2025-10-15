package piscine

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
	// Validate base
	if !isValidBase(base) {
		printString("NV")
		return
	}

	baseLen := len(base)

	if nbr < 0 {
		z01.PrintRune('-')
		// To handle negative nbr safely, convert to positive by multiplying by -1
		// Careful with MinInt, use int64 or similar if needed
		// But here int is sufficient for the task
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

func printString(s string) {
	for _, c := range s {
		z01.PrintRune(c)
	}
}
