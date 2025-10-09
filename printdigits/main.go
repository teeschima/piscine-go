package main

import "github.com/01-edu/z01"

func main() {
	for b := 0; b <= 9; b++ {
		z01.PrintRune(rune(b + '0'))
	}
	z01.PrintRune('\n')
}
