package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

func printFromReader(r io.Reader) error {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		fmt.Println(line)
	}
	return scanner.Err()
}

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		// Read from stdin
		err := printFromReader(os.Stdin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
			os.Exit(1)
		}
	} else {
		for _, filename := range args {
			file, err := os.Open(filename)
			if err != nil {
				fmt.Fprintf(os.Stderr, "ERROR: open %s: %v\n", filename, err)
				os.Exit(1)
			}

			err = printFromReader(file)
			file.Close()
			if err != nil {
				fmt.Fprintf(os.Stderr, "ERROR: reading %s: %v\n", filename, err)
				os.Exit(1)
			}
		}
	}
}
