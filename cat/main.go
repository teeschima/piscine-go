package main

import (
	"bufio"
	"io"
	"os"
	"strings"

	"github.com/01-edu/z01"
)

func printStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}

func printErr(prefix, filename string, err error) {
	// err.Error() may be: "open filename: no such file or directory"
	// We want to trim the repeated "open filename:" part from error string
	errMsg := err.Error()

	// Remove prefix "open <filename>: " from errMsg if present
	removePrefix := "open " + filename + ": "
	if strings.HasPrefix(errMsg, removePrefix) {
		errMsg = strings.TrimPrefix(errMsg, removePrefix)
	}

	printStr(prefix)
	printStr(filename)
	printStr(": ")
	printStr(errMsg)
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
		err := printFromReader(os.Stdin)
		if err != nil {
			printErr("ERROR: ", "", err)
			os.Exit(1)
		}
		return
	}

	for _, filename := range args {
		file, err := os.Open(filename)
		if err != nil {
			printErr("ERROR: open ", filename, err)
			os.Exit(1)
		}

		err = printFromReader(file)
		file.Close()
		if err != nil {
			printErr("ERROR: reading ", filename, err)
			os.Exit(1)
		}
	}
}
