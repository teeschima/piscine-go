package piscine

// Sqrt returns the square root of nb if it's a whole number
// Returns 0 if the square root is not a whole number or if nb is negative
func Sqrt(nb int) int {
	// Step 1: Handle negative numbers
	// Square root of negative numbers is not a real number
	// Return 0 as per requirements
	if nb < 0 {
		return 0
	}

	// Step 2: Handle special case - 0 and 1
	// √0 = 0
	// √1 = 1
	// These are perfect squares
	if nb == 0 || nb == 1 {
		return nb
	}

	// Step 3: Use iterative approach to find square root
	// We'll check each number starting from 1
	// until we find a number whose square equals nb
	// or until the square exceeds nb
	//
	// Optimization: We only need to check up to nb/2
	// because for any number > 2, its square root is less than half of it
	// Example: √100 = 10, and 10 < 100/2 (50)
	//
	// Better optimization: Check up to nb itself but break early
	// when i*i > nb (no point continuing)

	for i := 1; i <= nb; i++ {
		square := i * i

		// If we found an exact match, i is the square root
		if square == nb {
			return i
		}

		// If square exceeds nb, no whole number square root exists
		// No need to continue checking larger numbers
		if square > nb {
			return 0
		}
	}

	// If we exit the loop without finding a match, return 0
	return 0
}
