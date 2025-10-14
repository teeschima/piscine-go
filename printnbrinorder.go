package piscine

import "github.com/01-edu/z01"

func PrintNbrInOrder(n int) {
	if n == 0 {
		z01.PrintRune('0')
		return
	}

	var digits []int

	// Extract digits
	for n > 0 {
		d := n % 10
		digits = append(digits, d)
		n /= 10
	}

	// Sort digits ascending (simple selection sort, since digits max 10)
	for i := 0; i < len(digits); i++ {
		for j := i + 1; j < len(digits); j++ {
			if digits[j] < digits[i] {
				digits[i], digits[j] = digits[j], digits[i]
			}
		}
	}

	// Print digits
	for _, d := range digits {
		z01.PrintRune(rune(d + '0'))
	}
}
