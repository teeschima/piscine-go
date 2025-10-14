package piscine

// FirstRune gets the first letter from a word
func FirstRune(s string) rune {
	// Turn the word into a list of letters
	letters := []rune(s)

	// If there are letters in the word, give back the first one
	if len(letters) > 0 {
		return letters[0]
	}

	// If the word is empty, give back 0
	return 0
}
