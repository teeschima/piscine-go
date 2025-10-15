package printparams
package main

import (
    "github.com/01-edu/z01"
    "os"
)

func main() {
    args := os.Args[1:] // skip the program name

    for _, arg := range args {
        for _, r := range arg {
            z01.PrintRune(r) // print each rune of the argument
        }
        z01.PrintRune('\n') // print newline after each argument
    }
}
