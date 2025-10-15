package piscine

func TrimAtoi(s string) int {
	sign := 1          // default positive
	numStr := ""       // string to accumulate digits
	signFound := false // track if '-' was found before digits
	digitsFound := false

	for i := 0; i < len(s); i++ {
		ch := s[i]

		if ch == '-' && !digitsFound && !signFound {
			// '-' sign before any digits found sets negative sign
			sign = -1
			signFound = true
		} else if ch >= '0' && ch <= '9' {
			// digit found, accumulate it
			numStr += string(ch)
			digitsFound = true
		} else if ch == '-' && digitsFound {
			// '-' after digits found is invalid, ignore this or break
			// According to the examples, this '-' is ignored and parsing continues
			// So just continue without changing sign
			// Or we can break, but examples parse ignoring this.
			continue
		} else if ch == '+' && !digitsFound {
			// '+' sign before digits can be ignored as per examples
			continue
		}
		// any other character ignored
	}

	// If no digits found, return 0
	if !digitsFound {
		return 0
	}

	// Convert accumulated digits to int
	result := 0
	for i := 0; i < len(numStr); i++ {
		result = result*10 + int(numStr[i]-'0')
	}

	return result * sign
}
