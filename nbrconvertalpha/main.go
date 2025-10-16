package main

import (
	"os"

	"github.com/01-edu/z01"
)

func atoii(s string) int {
	sliceS := []rune(s)
	var n int
	for i := 0; i < len(sliceS); i++ {
		n = n*10 + int(sliceS[i]-'0')
	}
	return n
}

func main() {
	args := os.Args[1:]
	isUpper := false

	if len(args) > 0 && args[0] == "--upper" {
		isUpper = true
		args = args[1:]
	}

	if len(args) == 0 {
		return
	}

	for i := 0; i < len(args); i++ {
		num := atoii(args[i])
		if num < 1 || num > 26 {
			z01.PrintRune(' ')
		} else {
			if isUpper {
				z01.PrintRune(rune(num + 64))
			} else {
				z01.PrintRune(rune(num + 96))
			}
		}
	}
	z01.PrintRune('\n')
}
