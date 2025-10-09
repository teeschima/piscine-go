package piscine

// Atoi converts a string to an int, handling + and - signs
func Atoi(s string) int {
	if len(s) == 0 {
		return 0
	}

	sign := 1
	index := 0

	// Check for sign at the beginning
	if s[0] == '+' || s[0] == '-' {
		if s[0] == '-' {
			sign = -1
		}
		index = 1
	}

	// If only sign with no digits, return 0
	if index >= len(s) {
		return 0
	}

	result := 0
	for i := index; i < len(s); i++ {
		char := s[i]
		if char < '0' || char > '9' {
			return 0
		}
		digit := int(char - '0')
		result = result*10 + digit
	}

	return result * sign
}
