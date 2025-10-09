package piscine

// DivMod divides a by b and stores the quotient in div and the remainder in mod
func DivMod(a int, b int, div *int, mod *int) {
	*div = a / b
	*mod = a % b
}
