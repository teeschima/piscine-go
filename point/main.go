package main

import (
	"github.com/01-edu/z01"
)

type point struct {
	x int
	y int
}

func printStr(s string) {
	for _, char := range s {
		z01.PrintRune(char)
	}
}

func printNumber(n int) {
	if n < 0 {
		z01.PrintRune('-')
		n = -n
	}
	if n >= 10 {
		printNumber(n / 10)
	}

	z01.PrintRune((rune)(n%10 + '0'))
}

func setPoint(ptr *point) {
	ptr.x = 42
	ptr.y = 21
}

func main() {
	points := &point{}

	setPoint(points)

	printStr("x = ")
	printNumber(points.x)

	printStr(", y = ")
	printNumber(points.y)

	z01.PrintRune('\n')
}
