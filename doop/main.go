package main

import "os"

func main() {
	// Check if we have exactly 3 arguments (excluding program name)
	if len(os.Args) != 4 {
		return
	}

	// Parse the first value
	val1, ok := atoi(os.Args[1])
	if !ok {
		return
	}

	operator := os.Args[2]

	// Parse the second value
	val2, ok := atoi(os.Args[3])
	if !ok {
		return
	}

	var result int64
	var valid bool

	// Perform the operation based on the operator
	switch operator {
	case "+":
		result, valid = add(val1, val2)
	case "-":
		result, valid = subtract(val1, val2)
	case "*":
		result, valid = multiply(val1, val2)
	case "/":
		if val2 == 0 {
			write("No division by 0\n")
			return
		}
		result, valid = divide(val1, val2)
	case "%":
		if val2 == 0 {
			write("No modulo by 0\n")
			return
		}
		result = val1 % val2
		valid = true
	default:
		return
	}

	if !valid {
		return
	}

	write(itoa(result) + "\n")
}

// atoi converts a string to int64
func atoi(s string) (int64, bool) {
	if len(s) == 0 {
		return 0, false
	}

	var neg bool
	var i int

	if s[0] == '-' {
		neg = true
		i = 1
	} else if s[0] == '+' {
		i = 1
	}

	if i >= len(s) {
		return 0, false
	}

	var num int64
	for ; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}

		digit := int64(s[i] - '0')

		// Check for overflow before multiplying and adding
		if num > (9223372036854775807-digit)/10 {
			return 0, false
		}

		num = num*10 + digit
	}

	if neg {
		if num > 9223372036854775808 {
			return 0, false
		}
		return -num, true
	}

	return num, true
}

// itoa converts int64 to string
func itoa(n int64) string {
	if n == 0 {
		return "0"
	}

	neg := n < 0
	if neg {
		if n == -9223372036854775808 {
			return "-9223372036854775808"
		}
		n = -n
	}

	var buf [20]byte
	i := len(buf)

	for n > 0 {
		i--
		buf[i] = byte(n%10) + '0'
		n /= 10
	}

	if neg {
		i--
		buf[i] = '-'
	}

	return string(buf[i:])
}

// write outputs a string to stdout
func write(s string) {
	os.Stdout.WriteString(s)
}

// add performs addition with overflow check
func add(a, b int64) (int64, bool) {
	if (b > 0 && a > 9223372036854775807-b) || (b < 0 && a < -9223372036854775808-b) {
		return 0, false
	}
	return a + b, true
}

// subtract performs subtraction with overflow check
func subtract(a, b int64) (int64, bool) {
	if (b < 0 && a > 9223372036854775807+b) || (b > 0 && a < -9223372036854775808+b) {
		return 0, false
	}
	return a - b, true
}

// multiply performs multiplication with overflow check
func multiply(a, b int64) (int64, bool) {
	if a == 0 || b == 0 {
		return 0, true
	}

	if a > 0 && b > 0 && a > 9223372036854775807/b {
		return 0, false
	}
	if a > 0 && b < 0 && b < -9223372036854775808/a {
		return 0, false
	}
	if a < 0 && b > 0 && a < -9223372036854775808/b {
		return 0, false
	}
	if a < 0 && b < 0 && a < 9223372036854775807/b {
		return 0, false
	}

	return a * b, true
}

// divide performs division with overflow check
func divide(a, b int64) (int64, bool) {
	if a == -9223372036854775808 && b == -1 {
		return 0, false
	}
	return a / b, true
}
