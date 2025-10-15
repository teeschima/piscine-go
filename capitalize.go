package piscine

func Capitalize(s string) string {
	runes := []rune(s)

	if len(runes) > 0 && runes[0] >= 'a' && runes[0] <= 'z' {
		runes[0] -= 32
	}

	for i := 0; i < len(runes); i++ {
		if runes[i] == ' ' || runes[i] == '+' || runes[i] == '4' {
			if runes[i+1] >= 'a' && runes[i+1] <= 'z' {
				runes[i+1] -= 32
			}
		}
	}

	return string(runes)
}
