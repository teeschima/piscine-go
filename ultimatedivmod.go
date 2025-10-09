package piscine

// UltimateDivMod divides the value pointed by a by the value pointed by b
// Stores the quotient in a and the remainder in b
func UltimateDivMod(a *int, b *int) {
	div := *a / *b
	mod := *a % *b
	*a = div
	*b = mod
}
