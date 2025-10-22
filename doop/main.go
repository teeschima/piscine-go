package main

import "os"

// converting string to integer
func atoi(s string) (int64, bool) {
	var n, sign int64 = 0, 1
	if s == "" {
		return 0, false
	}
	if s[0] == '-' {
		sign = -1
		s = s[1:]
	} else if s[0] == '+' {
		s = s[1:]
	}
	if s == "" {
		return 0, false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int64(c-'0')
	}
	return n * sign, true
}

// helps print string
func PrintString(s string) {
	os.Stdout.Write([]byte(s))
}

// prints integer
func printNum(n int64) {
	if n == 0 {
		PrintString("0\n")
		return
	}

	if n < 0 {
		PrintString("-")
		n = -n
	}
	var rev []byte
	for n > 0 {
		rev = append(rev, byte('0'+n%10))
		n /= 10
	}
	for i := len(rev) - 1; i >= 0; i-- {
		os.Stdout.Write([]byte{rev[i]})
	}
	PrintString("\n")
}

func main() {
	a := os.Args
	if len(a) != 4 {
		return
	}
	x, ok1 := atoi(a[1])
	y, ok2 := atoi(a[3])
	if !ok1 || !ok2 {
		return
	}

	op := a[2]

	// handles extreme cases
	const max, min = 9223372036854775807, -9223372036854775808

	if op == "+" {
		if (x > 0 && y > max-x) || (x < 0 && y < min-x) {
			return
		}
		printNum(x + y)
	} else if op == "-" {
		if (y > 0 && x < min+y) || (y < 0 && x > max+y) {
			return
		}
		printNum(x - y)
	} else if op == "*" {
		if x != 0 && (x*(y)/x != y) {
			return
		}
		printNum(x * y)
	} else if op == "/" {
		if y == 0 {
			PrintString("No division by 0\n")
			return
		}
		printNum(x / y)
	} else if op == "%" {
		if y == 0 {
			PrintString("No modulo by 0\n")
			return
		}
		printNum(x % y)
	}
}
