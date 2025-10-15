package piscine

import "unicode"

func Capitalize(s string) string {
	result := []rune{} // use rune slice for unicode safety
	inWord := false    // track if we're inside a word

	for _, ch := range s {
		if unicode.IsLetter(ch) || unicode.IsDigit(ch) {
			if !inWord {
				// Start of a new word
				inWord = true
				if unicode.IsLetter(ch) {
					ch = unicode.ToUpper(ch) // capitalize first letter
				}
				// digits stay unchanged
			} else {
				// Inside a word, lowercase letters
				if unicode.IsLetter(ch) {
					ch = unicode.ToLower(ch)
				}
				// digits stay unchanged
			}
		} else {
			// Non-alphanumeric character - word boundary
			inWord = false
			// keep character as-is
		}
		result = append(result, ch)
	}
	return string(result)
}
