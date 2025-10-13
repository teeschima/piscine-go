package piscine

import "fmt"

// EightQueens prints all solutions to the 8 queens puzzle.
func EightQueens() {
	positions := make([]int, 8) // positions[c] = row of queen in column c
	solve(positions, 0)
}

// solve tries to place a queen in column 'col' and recursively solves next columns.
func solve(positions []int, col int) {
	if col == 8 {
		// All queens placed, print solution
		for _, row := range positions {
			fmt.Print(row + 1) // convert 0-based row to 1-based output
		}
		fmt.Println()
		return
	}

	// Try each row in the current column
	for row := 0; row < 8; row++ {
		if isSafe(positions, col, row) {
			positions[col] = row    // place queen
			solve(positions, col+1) // recurse to next column
			// No need to remove queen explicitly due to overwrite in next iteration
		}
	}
}

// isSafe checks if placing a queen at (col, row) is safe given positions so far.
func isSafe(positions []int, col, row int) bool {
	for c := 0; c < col; c++ {
		r := positions[c]
		if r == row {
			// Same row conflict
			return false
		}
		if abs(r-row) == abs(c-col) {
			// Diagonal conflict
			return false
		}
	}
	return true
}

// abs returns the absolute value of an integer.
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
