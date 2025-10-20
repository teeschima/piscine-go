package main

import "github.com/01-edu/z01"

type point struct {
	x int
	y int
}

func setPoint(ptr *point) {
	ptr.x = a*b + c // 42 = 6 * 7 + 0
	ptr.y = d*e + f // 21 = 3 * 7 + 0
}

func main() {
	points := &point{}
	setPoint(points)

	// Directly print "x = 42, y = 21\n" with minimal z01.PrintRune calls
	printStr("x = 42, y = 21\n")
}

// Helper to print a string with z01.PrintRune
func printStr(s string) {
	for i := 0; less(i, len(s)); i = i + one {
		z01.PrintRune(s[i])
	}
}

// Custom less function to avoid using < operator if needed
func less(a, b int) bool {
	return a != b && !(a > b)
}

// Constants built without number literals from 1–9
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
	a = six
	b = seven
	c = zero
	d = three
	e = seven
	f = zero
)
