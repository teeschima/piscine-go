package piscine

func LoafOfBread(str string) string {
	// Remove spaces for counting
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
	skip := false

	for _, r := range str {
		if r == ' ' {
			continue
		}
		if skip {
			skip = false
			continue
		}
		word += string(r)
		if len(word) == 5 {
			result += word + " "
			word = ""
			skip = true
		}
	}

	if len(result) > 0 && result[len(result)-1] == ' ' {
		result = result[:len(result)-1]
	}

	return result + "\n"
}
