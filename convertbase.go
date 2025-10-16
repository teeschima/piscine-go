package piscine

func indexOf(s string, r rune) int {
	for i, c := range s {
		if c == r {
			return i
		}
	}
	return -1
}

func atoiBase(nbr string, base string) int {
	baseLen := len(base)
	num := 0
	for _, c := range nbr {
		pos := indexOf(base, c)
		if pos == -1 {
			return 0 // invalid digit, though input is guaranteed valid
		}
		num = num*baseLen + pos
	}
	return num
}

func itoaBase(num int, base string) string {
	if num == 0 {
		return string(base[0])
	}

	baseLen := len(base)
	var res []rune

	for num > 0 {
		res = append([]rune{rune(base[num%baseLen])}, res...)
		num /= baseLen
	}

	return string(res)
}

func ConvertBase(nbr, baseFrom, baseTo string) string {
	num := atoiBase(nbr, baseFrom)
	return itoaBase(num, baseTo)
}
