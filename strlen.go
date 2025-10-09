package piscine

// StrLen counts the runes in a string and returns the count
func StrLen(s string) int {
	count := 0
	for range s {
		count++
	}
	return count
}
