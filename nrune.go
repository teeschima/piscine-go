package piscine

// NRune returns the nth rune of a string, or 0 if not possible
func NRune(s string, n int) rune {
	runes := []rune(s)

	// Check if n is valid (must be >= 1 and <= length)
	if n < 1 || n > len(runes) {
		return 0
	}

	// Return the nth rune (n-1 because indexing starts at 0)
	return runes[n-1]
}
