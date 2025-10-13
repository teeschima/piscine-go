package piscine

// RecursivePower calculates nb to the power of power using recursion
// Returns 0 for negative powers
// Overflows are not handled as per requirements
func RecursivePower(nb int, power int) int {
	// Step 1: Handle negative power (error case)
	// Negative powers would result in fractional values
	// Example: 2^(-3) = 1/8 = 0.125
	// Since we return int, we return 0 for negative powers
	if power < 0 {
		return 0
	}

	// Step 2: Base case - power equals 0
	// Mathematical rule: any number to the power of 0 equals 1
	// Examples: 5^0 = 1, 100^0 = 1, 0^0 = 1 (by convention)
	// This is where the recursion stops
	if power == 0 {
		return 1
	}

	// Step 3: Recursive case
	// Power formula: nb^power = nb × nb^(power-1)
	// The function calls itself with (power - 1)
	// Example for nb=4, power=3:
	//   4^3 = 4 × 4^2
	//   4^2 = 4 × 4^1
	//   4^1 = 4 × 4^0
	//   4^0 = 1 (base case reached)
	//   Then unwind: 4^1 = 4×1 = 4, 4^2 = 4×4 = 16, 4^3 = 4×16 = 64
	return nb * RecursivePower(nb, power-1)
}
