package piscine

func Capitalize(s string) string {
	runes := []rune(s)
	inWord := false

	for i := 0; i < len(runes); i++ {
		if (runes[i] >= 'a' && runes[i] <= 'z') || (runes[i] >= 'A' && runes[i] <= 'Z') || (runes[i] >= '0' && runes[i] <= '9') {
			if !inWord {

				inWord = true
				if runes[i] >= 'a' && runes[i] <= 'z' {
					runes[i] = runes[i] - 32
				}
			} else {

				if runes[i] >= 'A' && runes[i] <= 'Z' {
					runes[i] = runes[i] + 32
				}
			}
		} else {

			inWord = false
		}
	}

	return string(runes)
}
