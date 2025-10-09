package piscine

// UltimatePointOne takes a pointer to a pointer to a pointer to an int and sets its value to 1
func UltimatePointOne(n ***int) {
	***n = 1
}
