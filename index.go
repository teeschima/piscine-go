package piscine

func Index(s string, toFind string) int {
	lenS := len(s)
	lenFind := len(toFind)

	// Edge case: empty toFind string
	if lenFind == 0 {
		return 0
	}

	// Loop through the main string
	for i := 0; i <= lenS-lenFind; i++ {
		if s[i:i+lenFind] == toFind {
			return i
		}
	}
	return -1
}
