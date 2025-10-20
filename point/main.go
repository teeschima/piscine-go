package main

import (
	"github.com/01-edu/z01"
)

type point struct {
	x int
	y int
}

func setPoint(ptr *point) {
	ptr.x = four*ten + two // 42
	ptr.y = two*ten + one  // 21
}

func main() {
	points := &point{}

	setPoint(points)

	printStr("x = ")
	printNbr(points.x)
	printStr(", y = ")
	printNbr(points.y)
	z01.PrintRune('\n')
}

// === Helpers ===

func printStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}

func printNbr(n int) {
	if n == zero {
		z01.PrintRune('0')
		return
	}
	if n < zero {
		z01.PrintRune('-')
		n = -n
	}

	var digits [10]int
	i := zero
	for n > zero {
		digits[i] = n % ten
		n /= ten
		i++
	}

	for j := i - one; j >= zero; j-- {
		z01.PrintRune(rune(digits[j] + '0'))
	}
}

// === Constants (no 1–9 literals allowed) ===

const (
	zero = iota
	one
	two
	three
	four
	five
	six
	seven
	eight
	nine
	ten = one + nine // 10
)
