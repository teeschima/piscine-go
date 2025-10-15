package main

import (
	"fmt"
	"os"
	"sort"
)

func main() {
	args := os.Args[1:] // Skip the program name
	sort.Strings(args)  // Sort args in ASCII order
	for _, arg := range args {
		fmt.Println(arg)
	}
}
