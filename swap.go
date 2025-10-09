package piscine

// Swap takes two pointers to int and swaps their contents
func Swap(a *int, b *int) {
	temp := *a
	*a = *b
	*b = temp
}
