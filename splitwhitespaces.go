package piscine

func SplitWhiteSpaces(s string) []string {
	var words []string
	start := -1

	for i, c := range s {
		if c == ' ' || c == '\t' || c == '\n' {
			if start != -1 {
				words = append(words, s[start:i])
				start = -1
			}
		} else {
			if start == -1 {
				start = i
			}
		}
	}

	// Add the last word if there is one
	if start != -1 {
		words = append(words, s[start:])
	}

	return words
}
