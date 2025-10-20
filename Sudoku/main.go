package main

import (
	"os"
	"sudoku/piscine"
)

func main() {
	args := os.Args[1:]
	piscine.ResolveSudoku(args)
}
