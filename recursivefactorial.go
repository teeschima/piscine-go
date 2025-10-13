package piscine

// RecursiveFactorial calculates the factorial of nb using recursion
// Returns 0 for invalid inputs (negative numbers or overflow cases)
func RecursiveFactorial(nb int) int {
	// Step 1: Handle negative numbers (error case)
	// Factorial is only defined for non-negative integers
	// Return 0 as per requirements
	if nb < 0 {
		return 0
	}

	// Step 2: Check for potential overflow
	// In Go, int can be 32-bit or 64-bit depending on architecture
	// For 64-bit int: 20! = 2432902008176640000 (fits)
	//                 21! = 51090942171709440000 (overflows)
	// Return 0 for values that would overflow
	if nb > 20 {
		return 0
	}

	// Step 3: Base case - stop recursion
	// 0! = 1 (by mathematical definition)
	// 1! = 1 (1 × 1 = 1)
	// This is where the recursion stops
	if nb == 0 || nb == 1 {
		return 1
	}

	// Step 4: Recursive case
	// Factorial formula: n! = n × (n-1)!
	// The function calls itself with (nb - 1)
	// Example for nb = 4:
	//   4! = 4 × 3!
	//   3! = 3 × 2!
	//   2! = 2 × 1!
	//   1! = 1 (base case reached)
	//   Then unwind: 2! = 2×1 = 2, 3! = 3×2 = 6, 4! = 4×6 = 24
	return nb * RecursiveFactorial(nb-1)
}
