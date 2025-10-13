package piscine

// IterativeFactorial calculates the factorial of nb using iteration
// Returns 0 for invalid inputs (negative numbers or overflow cases)
func IterativeFactorial(nb int) int {
	// Step 1: Handle negative numbers
	// Factorial is only defined for non-negative integers
	// If nb < 0, return 0 as per requirements
	if nb < 0 {
		return 0
	}

	// Step 2: Handle base cases
	// 0! = 1 (by mathematical definition)
	// 1! = 1 (1 × 1 = 1)
	if nb == 0 || nb == 1 {
		return 1
	}

	// Step 3: Check for potential overflow
	// In Go, int can be 32-bit or 64-bit depending on architecture
	// For 64-bit int: 20! = 2432902008176640000 (fits)
	//                 21! = 51090942171709440000 (overflows)
	// For safety, we limit to 20
	if nb > 20 {
		return 0
	}

	// Step 4: Calculate factorial iteratively
	// Initialize result to 1 (multiplicative identity)
	result := 1

	// Multiply result by each number from 2 to nb
	// Example for nb = 4:
	//   i = 2: result = 1 × 2 = 2
	//   i = 3: result = 2 × 3 = 6
	//   i = 4: result = 6 × 4 = 24
	for i := 2; i <= nb; i++ {
		result *= i
	}

	// Step 5: Return the final result
	return result
}
