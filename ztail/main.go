package main

import (
	"fmt"
	"os"
	"strconv"
)

func printTail(filename string, count int) error {
	f, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer f.Close()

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

	count, err := strconv.Atoi(args[1])
	if err != nil || count <= 0 {
		fmt.Fprintf(os.Stderr, "Invalid count value\n")
		os.Exit(1)
	}

	files := args[2:]
	errorOccurred := false

	for i, file := range files {
		if len(files) > 1 {
			if i > 0 {
				fmt.Println()
			}
			fmt.Printf("==> %s <==\n", file)
		}

		err := printTail(file, count)
		if err != nil {
			fmt.Println(err.Error())
			errorOccurred = true
		}
	}

	if errorOccurred {
		os.Exit(1)
	}
}
