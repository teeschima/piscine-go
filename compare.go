package piscine

// Compare compares two strings and returns:
// 0 if they are equal
// -1 if a < b
// 1 if a > b
func Compare(a, b string) int {
	if a == b {
		return 0
	}
	if a < b {
		return -1
	}
	return 1
}
