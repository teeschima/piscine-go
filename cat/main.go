package main

import (
	"bufio"
	"io"
	"os"

	"github.com/01-edu/z01"
)

func printStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}

func printErr(prefix, msg string) {
	printStr(prefix)
	printStr(msg)
	printStr("\n")
}

func printFromReader(r io.Reader) error {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		printStr(line)
		printStr("\n")
	}
	return scanner.Err()
}

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		// read from stdin
		err := printFromReader(os.Stdin)
		if err != nil {
			printErr("ERROR: ", err.Error())
			os.Exit(1)
		}
		return
	}

	for _, filename := range args {
		file, err := os.Open(filename)
		if err != nil {
			printErr("ERROR: open "+filename+": ", err.Error())
			os.Exit(1)
		}
		err = printFromReader(file)
		file.Close()
		if err != nil {
			printErr("ERROR: reading "+filename+": ", err.Error())
			os.Exit(1)
		}
	}
}
