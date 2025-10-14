package piscine

func TrimAtoi(s string) int {
	sign := 1
	num := 0
	foundDigit := false
	signProcessed := false

	for _, r := range s {
		// If sign not processed and no digits found yet, check for sign
		if !signProcessed && !foundDigit {
			if r == '-' {
				sign = -1
				signProcessed = true
				continue
			} else if r == '+' {
				signProcessed = true
				continue
			}
		}

		// Process digits
		if r >= '0' && r <= '9' {
			foundDigit = true
			num = num*10 + int(r-'0')
		} else if foundDigit {
			// Stop parsing after digits end
			break
		}
	}

	if !foundDigit {
		return 0
	}

	return sign * num
}
