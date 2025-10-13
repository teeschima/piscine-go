package piscine

func IterativeFactorial(nb int) int {
	// Handle invalid input (negative numbers)
	if nb < 0 {
		return 0
	}

	// Handle overflow: factorial of numbers > 20 overflows int (64-bit)
	// 20! = 2432902008176640000 (fits in int64)
	// 21! = 51090942171709440000 (overflows int64)
	if nb > 20 {
		return 0
	}

	// Base case: 0! = 1
	if nb == 0 {
		return 1
	}

	// Iterative calculation
	result := 1
	for i := 1; i <= nb; i++ {
		result *= i
	}

	return result
}
