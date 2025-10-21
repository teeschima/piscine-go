package main

import (
	"fmt"
	"os"
)

func parsePositiveInt(s string) (int, error) {
	var n int
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, fmt.Errorf("invalid number")
		}
		n = n*10 + int(c-'0')
	}
	if n <= 0 {
		return 0, fmt.Errorf("number must be positive")
	}
	return n, nil
}

func printTailContent(f *os.File, count int) error {
	fi, err := f.Stat()
	if err != nil {
		return err
	}

	size := fi.Size()
	var start int64 = 0
	if size > int64(count) {
		start = size - int64(count)
	}

	_, err = f.Seek(start, 0)
	if err != nil {
		return err
	}

	buf := make([]byte, count)
	n, err := f.Read(buf)
	// Since we cannot import "io", compare error string to detect EOF
	if err != nil && err.Error() != "EOF" {
		return err
	}

	fmt.Printf("%s", buf[:n])
	return nil
}

func main() {
	args := os.Args[1:]
	if len(args) < 3 || args[0] != "-c" {
		fmt.Fprintf(os.Stderr, "Usage: %s -c <count> <file>...\n", os.Args[0])
		os.Exit(1)
	}

	count, err := parsePositiveInt(args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid count value\n")
		os.Exit(1)
	}

	files := args[2:]
	errorOccurred := false
	printedFileCount := 0
	prevWasError := false

	for _, file := range files {
		f, err := os.Open(file)
		if err != nil {
			fmt.Fprintln(os.Stderr, err.Error())
			errorOccurred = true
			prevWasError = true
			continue
		}

		if prevWasError && printedFileCount == 0 {
			fmt.Println()
		} else if printedFileCount > 0 {
			fmt.Println()
		}

		fmt.Printf("==> %s <==\n", file)

		err = printTailContent(f, count)
		f.Close()
		if err != nil {
			fmt.Fprintln(os.Stderr, err.Error())
			errorOccurred = true
		}

		printedFileCount++
		prevWasError = false
	}

	if errorOccurred {
		os.Exit(1)
	}
}
