package piscine

// LastRune returns the last rune of a string
func LastRune(s string) rune {
	runes := []rune(s)
	return runes[len(runes)-1]
}
