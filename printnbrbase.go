package piscine

import "github.com/01-edu/z01"

func isValidBase(base string) bool {
	if len(base) < 2 {
		return false
	}
	for i, char := range base {
		if char == '+' || char == '-' {
			return false
		}
		for j := i + 1; j < len(base); j++ {
			if char == rune(base[j]) {
				return false
			}
		}
	}
	return true
}

func recursivePrint(nbr int64, base string, baseLen int64) {
	if nbr <= -baseLen || nbr >= baseLen {
		recursivePrint(nbr/baseLen, base, baseLen)
	}

	remainder := nbr % baseLen

	if remainder < 0 {
		remainder = -remainder
	}

	z01.PrintRune(rune(base[remainder]))
}

func PrintNbrBase(nbr int, base string) {
	if !isValidBase(base) {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}

	longNbr := int64(nbr)
	baseLen := int64(len(base))

	if longNbr < 0 {
		z01.PrintRune('-')
	}

	recursivePrint(longNbr, base, baseLen)
}
