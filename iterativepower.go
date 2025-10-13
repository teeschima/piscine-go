package piscine

// IterativePower calculates nb to the power of power using iteration
// Returns 0 for negative powers
// Overflows are not handled as per requirements
func IterativePower(nb int, power int) int {
	// Step 1: Handle negative power (error case)
	// Negative powers would result in fractional values
	// Example: 2^(-3) = 1/8 = 0.125
	// Since we return int, we return 0 for negative powers
	if power < 0 {
		return 0
	}

	// Step 2: Handle special case - power = 0
	// Mathematical rule: any number to the power of 0 equals 1
	// Examples: 5^0 = 1, 100^0 = 1, even 0^0 = 1 (by convention)
	if power == 0 {
		return 1
	}

	// Step 3: Initialize result
	// Start with 1 (multiplicative identity)
	// We'll multiply this by nb, power times
	result := 1

	// Step 4: Iterative multiplication
	// Multiply result by nb exactly 'power' times
	// Example for nb=4, power=3:
	//   i=1: result = 1 × 4 = 4
	//   i=2: result = 4 × 4 = 16
	//   i=3: result = 16 × 4 = 64
	for i := 1; i <= power; i++ {
		result *= nb
	}

	// Step 5: Return the final result
	return result
}
