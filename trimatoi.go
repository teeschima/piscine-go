package piscine

func TrimAtoi(s string) int {
	sign := 1
	numStarted := false
	num := 0

	for _, r := range s {
		if !numStarted {
			if r == '-' {
				sign = -1
				numStarted = true
				continue
			}
			if r == '+' {
				// + sign, just start number
				numStarted = true
				continue
			}
		}

		if r >= '0' && r <= '9' {
			numStarted = true
			num = num*10 + int(r-'0')
		} else if numStarted {
			// Stop parsing after digits ended
			break
		}
	}

	return sign * num
}
