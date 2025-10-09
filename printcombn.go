package piscine

import "github.com/01-edu/z01"

func PrintCombN(n int) {
	digits := make([]int, n)
	for i := 0; i < n; i++ {
		digits[i] = i
	}

	printCombs(digits, n, 0)
	z01.PrintRune('\n')
}

func printCombs(digits []int, n int, first int) {
	if first == 1 {
		z01.PrintRune(',')
		z01.PrintRune(' ')
	}

	for i := 0; i < n; i++ {
		z01.PrintRune(rune(digits[i] + '0'))
	}

	if !increment(digits, n) {
		return
	}

	printCombs(digits, n, 1)
}

func increment(digits []int, n int) bool {
	i := n - 1
	max := 9

	for i >= 0 {
		if digits[i] < max {
			digits[i]++
			for j := i + 1; j < n; j++ {
				digits[j] = digits[j-1] + 1
			}
			return true
		}
		i--
		max--
	}

	return false
}
