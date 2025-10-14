package piscine

// AlphaCount returns the number of letters in the Latin alphabet in the string.
func AlphaCount(s string) int {
	count := 0
	for _, r := range s {
		// Check if rune is between 'A'-'Z' or 'a'-'z'
		if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') {
			count++
		}
	}
	return count
}
