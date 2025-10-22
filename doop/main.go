package main

import (
	"os"
)

const (
	MaxInt64 = 9223372036854775807
	MinInt64 = -9223372036854775808
)

// Atoi converts string to int64, returns valid=false if invalid
func Atoi(s string) (int64, bool) {
	var n int64
	neg := false
	i := 0

	if s == "" {
		return 0, false
	}

	if s[0] == '-' {
		neg = true
		i++
	} else if s[0] == '+' {
		i++
	}

	if i == len(s) {
		return 0, false
	}

	for ; i < len(s); i++ {
		ch := s[i]
		if ch < '0' || ch > '9' {
			return 0, false
		}
		digit := int64(ch - '0')

		// check for overflow
		if neg {
			if -n < (MinInt64+digit)/10 {
				return 0, false
			}
		} else {
			if n > (MaxInt64-digit)/10 {
				return 0, false
			}
		}

		n = n*10 + digit
	}

	if neg {
		n = -n
	}
	return n, true
}

// Itoa converts int64 to string
func Itoa(n int64) string {
	if n == 0 {
		return "0"
	}

	var buf [20]byte
	i := len(buf)

	neg := n < 0
	if neg {
		n = -n
	}

	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}

	if neg {
		i--
		buf[i] = '-'
	}

	return string(buf[i:])
}

func main() {
	args := os.Args[1:]
	if len(args) != 3 {
		return
	}

	a, ok1 := Atoi(args[0])
	op := args[1]
	b, ok2 := Atoi(args[2])

	if !ok1 || !ok2 {
		return
	}

	var result int64
	switch op {
	case "+":
		if (b > 0 && a > MaxInt64-b) || (b < 0 && a < MinInt64-b) {
			return
		}
		result = a + b
	case "-":
		if (b < 0 && a > MaxInt64+b) || (b > 0 && a < MinInt64+b) {
			return
		}
		result = a - b
	case "*":
		if a != 0 && (b > MaxInt64/a || b < MinInt64/a) {
			return
		}
		result = a * b
	case "/":
		if b == 0 {
			os.Stdout.Write([]byte("No division by 0\n"))
			return
		}
		if a == MinInt64 && b == -1 {
			return
		}
		result = a / b
	case "%":
		if b == 0 {
			os.Stdout.Write([]byte("No modulo by 0\n"))
			return
		}
		result = a % b
	default:
		return
	}

	output := Itoa(result) + "\n"
	os.Stdout.Write([]byte(output))
}
