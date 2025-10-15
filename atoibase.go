package piscine

func isValidBase(base string) bool {
	if len(base) < 2 {
		return false
	}

	for i, c := range base {
		if c == '+' || c == '-' {
			return false
		}
		for j := i + 1; j < len(base); j++ {
			if c == rune(base[j]) {
				return false
			}
		}
	}
	return true
}

func indexInBase(c rune, base string) int {
	for i, bc := range base {
		if c == bc {
			return i
		}
	}
	return -1
}

func AtoiBase(s string, base string) int {
	if !isValidBase(base) {
		return 0
	}

	baseLen := len(base)
	result := 0

	for _, c := range s {
		digit := indexInBase(c, base)
		// According to the instructions, s contains only valid characters from base.
		// So digit will never be -1. But safe to check anyway.
		if digit == -1 {
			return 0
		}

		result = result*baseLen + digit
	}

	return result
}
