package piscine

import "unicode"

func Capitalize(s string) string {
	result := []rune{}
	inWord := false

	for _, ch := range s {
		if unicode.IsLetter(ch) || unicode.IsDigit(ch) {
			if !inWord {
				// First character of a word: capitalize if letter
				inWord = true
				if unicode.IsLetter(ch) {
					ch = unicode.ToUpper(ch)
				}
			} else {
				// Inside a word: lowercase letters, digits unchanged
				if unicode.IsLetter(ch) {
					ch = unicode.ToLower(ch)
				}
			}
		} else {
			// Non-alphanumeric chars reset the word state
			inWord = false
		}
		result = append(result, ch)
	}

	return string(result)
}
