package piscine

// Fibonacci returns the value at position index in the Fibonacci sequence
// Returns -1 for negative indices
// Sequence: 0, 1, 1, 2, 3, 5, 8, 13, 21, 34, ...
func Fibonacci(index int) int {
	// Step 1: Handle negative index (error case)
	// Fibonacci is not defined for negative positions
	// Return -1 as per requirements
	if index < 0 {
		return -1
	}

	// Step 2: Base case 1 - index 0
	// The Fibonacci sequence starts with 0 at position 0
	// This is the first base case that stops recursion
	if index == 0 {
		return 0
	}

	// Step 3: Base case 2 - index 1
	// The second number in the sequence is 1 at position 1
	// This is the second base case that stops recursion
	if index == 1 {
		return 1
	}

	// Step 4: Recursive case
	// Fibonacci formula: F(n) = F(n-1) + F(n-2)
	// Each Fibonacci number is the sum of the two preceding numbers
	//
	// Example for index = 4:
	//   F(4) = F(3) + F(2)
	//   F(3) = F(2) + F(1)
	//   F(2) = F(1) + F(0)
	//   F(1) = 1 (base case)
	//   F(0) = 0 (base case)
	//
	// Then unwind and add:
	//   F(2) = 1 + 0 = 1
	//   F(3) = 1 + 1 = 2
	//   F(4) = 2 + 1 = 3
	return Fibonacci(index-1) + Fibonacci(index-2)
}
