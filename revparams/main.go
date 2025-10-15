package revparams
package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	// Loop from the last argument to the first (excluding os.Args[0])
	for i := len(os.Args) - 1; i > 0; i-- {
		arg := os.Args[i]
		for _, r := range arg {
			z01.PrintRune(r)
		}
		z01.PrintRune('\n')
	}
}
