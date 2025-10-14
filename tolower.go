package piscine

func ToLower(s string) string {
	result := []rune(s)
	for i, r := range result {
		if r >= 'A' && r <= 'Z' {
			// Convert to lowercase by adding the difference
			result[i] = r + ('a' - 'A')
		}
	}
	return string(result)
}
