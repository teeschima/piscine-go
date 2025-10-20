package main

import (
	"bufio"
	"fmt"
	"io"
	"os"

	"github.com/01-edu/z01"
)

func printRune(r rune) {
	// print rune using z01.PrintRune
	// but since you mention z01.PrintRune, I'll implement as:
	z01.PrintRune(r)
}

func printString(s string) {
	for _, r := range s {
		printRune(r)
	}
}

func printFile(filename string) error {
	f, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	reader := bufio.NewReader(f)
	for {
		r, _, err := reader.ReadRune()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		printRune(r)
	}
	return nil
}

func printStdin() error {
	reader := bufio.NewReader(os.Stdin)
	for {
		r, _, err := reader.ReadRune()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		printRune(r)
	}
	return nil
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		// read from stdin
		err := printStdin()
		if err != nil {
			os.Exit(1)
		}
		return
	}

	for _, filename := range args {
		err := printFile(filename)
		if err != nil {
			fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
			os.Exit(1)
		}
	}
}
