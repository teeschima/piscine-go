package piscine

import (
	"unicode"
)

func Capitalize(s string) string {
	runes := []rune(s)
	inWord := false

	for i := 0; i < len(runes); i++ {
		if unicode.IsLetter(runes[i]) || unicode.IsDigit(runes[i]) {
			if !inWord {
				// Start of a new word: uppercase first letter
				runes[i] = unicode.ToUpper(runes[i])
				inWord = true
			} else {
				// Inside a word: lowercase
				runes[i] = unicode.ToLower(runes[i])
			}
		} else {
			// Non-alphanumeric character, so word ended
			inWord = false
		}
	}
	return string(runes)
}
