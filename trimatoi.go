package piscine

// TrimAtoi extracts digits from a string and converts them to an integer
// Handles the '-' sign at the beginning to determine if the result is negative
// Returns 0 if no digits are found
func TrimAtoi(s string) int {
	// Step 1: Initialize variables
	result := 0         // Will store the final integer value
	isNegative := false // Tracks if we've seen a '-' sign before any digits
	foundDigit := false // Tracks if we've found at least one digit

	// Step 2: Iterate through each character in the string
	for _, char := range s {

		// Step 3: Check if character is a digit (0-9)
		// In ASCII/Unicode: '0' = 48, '1' = 49, ..., '9' = 57
		// We check if the character falls within this range
		if char >= '0' && char <= '9' {
			// Convert rune to its numeric value
			// Example: '5' (ASCII 53) - '0' (ASCII 48) = 5
			digit := int(char - '0')

			// Build the number by multiplying previous result by 10
			// and adding the new digit
			// Example: "123"
			//   '1': result = 0*10 + 1 = 1
			//   '2': result = 1*10 + 2 = 12
			//   '3': result = 12*10 + 3 = 123
			result = result*10 + digit

			// Mark that we've found at least one digit
			foundDigit = true

		} else if char == '-' && !foundDigit {
			// Step 4: Handle the '-' sign
			// Only consider '-' if it appears BEFORE any digits
			// Example: "-123" → negative
			// Example: "12-3" → '-' is ignored (digit already found)
			isNegative = true
		}
		// All other characters (letters, spaces, '+', etc.) are ignored
	}

	// Step 5: Return 0 if no digits were found
	if !foundDigit {
		return 0
	}

	// Step 6: Apply negative sign if needed
	if isNegative {
		result = -result
	}

	return result
}
