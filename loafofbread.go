package piscine

func LoafOfBread(str string) string {
	// Remove all spaces from the string
	filtered := ""
	for _, char := range str {
		if char != ' ' {
			filtered += string(char)
		}
	}

	// Check if the filtered string is less than 5 characters
	if len(filtered) < 5 {
		return "Invalid Output\n"
	}

	result := ""
	i := 0

	for i < len(filtered) {
		// Take up to 5 characters
		word := ""
		count := 0
		for i < len(filtered) && count < 5 {
			word += string(filtered[i])
			i++
			count++
		}

		// Add the word with newline
		result += word + "\n"

		// Skip the next character if it exists and we took a full 5 characters
		if count == 5 && i < len(filtered) {
			i++
		}
	}

	return result
}
