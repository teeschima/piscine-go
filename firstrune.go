package piscine

// FirstRune returns the first rune (character) of a string
// If the string is empty, it returns the zero value for rune (0)
func FirstRune(s string) rune {
	// Step 1: Check if the string is empty
	// An empty string has no characters, so we need to handle this case
	// The zero value for rune is 0 (which represents the null character)
	if len(s) == 0 {
		return 0
	}

	// Step 2: Use range to iterate over the string
	// In Go, when you range over a string, it iterates over runes (not bytes)
	// The range loop automatically handles multi-byte UTF-8 characters
	//
	// We only need the first rune, so we return immediately
	// The loop variable 'char' receives each rune in the string
	for _, char := range s {
		return char // Return the first rune immediately
	}

	// Step 3: Fallback (this line is actually unreachable)
	// If the string is not empty, the loop will always execute at least once
	// But Go requires a return statement at the end of the function
	return 0
}

// Alternative implementation using direct indexing:
// This is simpler but works the same way
/*
func FirstRune(s string) rune {
	// Convert string to rune slice and get first element
	runes := []rune(s)
	if len(runes) == 0 {
		return 0
	}
	return runes[0]
}
*/

// Another alternative using range with immediate return:
/*
func FirstRune(s string) rune {
	for _, char := range s {
		return char
	}
	return 0  // Returns 0 if string is empty
}
*/
