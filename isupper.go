package piscine

func IsUpper(s string) bool {
	for _, r := range s {
		// Check if rune is uppercase Latin letter
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return true
}
