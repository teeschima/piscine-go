package piscine

func Rot14(s string) string {
	result := ""

	for _, char := range s {
		if char >= 'a' && char <= 'z' {
			// Lowercase letters
			newChar := char + 14
			if newChar > 'z' {
				newChar = newChar - 26
			}
			result += string(newChar)
		} else if char >= 'A' && char <= 'Z' {
			// Uppercase letters
			newChar := char + 14
			if newChar > 'Z' {
				newChar = newChar - 26
			}
			result += string(newChar)
		} else {
			// Non-alphabetic characters remain unchanged
			result += string(char)
		}
	}

	return result
}
