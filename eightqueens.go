package piscine

import "fmt"

// isSafe checks if placing a queen at row 'r', column 'c' is safe
// given the current partial solution in 'positions'.
func isSafe(positions []int, c, r int) bool {
    for i := 0; i < c; i++ {
        // Check if row conflicts
        if positions[i] == r {
            return false
