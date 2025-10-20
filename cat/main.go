package main

import (
	"bufio"
	"io"
	"os"

	"github.com/01-edu/z01"
)

func printRune(r rune) {
	z01.PrintRune(r)
}

func printReader(rdr io.RuneReader) error {
	for {
		r, _, err := rdr.ReadRune()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		printRune(r)
	}
}

func printFile(name string) error {
	f, err := os.Open(name)
	if err != nil {
		return err
	}
	defer f.Close()
	return printReader(bufio.NewReader(f))
}

func printStdin() error {
	return printReader(bufio.NewReader(os.Stdin))
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		if err := printStdin(); err != nil {
			_, _ = os.Stderr.WriteString("ERROR: " + err.Error() + "\n")
			os.Exit(1)
		}
		return
	}

	for _, name := range args {
		if err := printFile(name); err != nil {
			_, _ = os.Stderr.WriteString("ERROR: " + err.Error() + "\n")
			os.Exit(1)
		}
	}
}
