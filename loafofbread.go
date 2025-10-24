package piscine

func LoafOfBread(str string) string {
	count := 0
	for _, r := range str {
		if r != ' ' {
			count++
		}
	}

	if count < 5 {
		return "Invalid Output\n"
	}

	result := ""
	word := ""
	letterCount := 0

	for _, r := range str {
		if r == ' ' {
			continue
		}
		letterCount++
		if letterCount%6 != 0 {
			word += string(r)
		}
		if len(word) == 5 {
			result += word + " "
			word = ""
		}
	}

	if len(word) > 0 {
		result += word
	}

	if len(result) > 0 && result[len(result)-1] == ' ' {
		result = result[:len(result)-1]
	}

	return result + "\n"
}
