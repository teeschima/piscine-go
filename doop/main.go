package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	// Check if we have exactly 3 arguments (excluding program name)
	if len(os.Args) != 4 {
		return
	}

	// Parse the first value
	val1, err := strconv.ParseInt(os.Args[1], 10, 64)
	if err != nil {
		return
	}

	operator := os.Args[2]

	// Parse the second value
	val2, err := strconv.ParseInt(os.Args[3], 10, 64)
	if err != nil {
		return
	}

	var result int64

	// Perform the operation based on the operator
	switch operator {
	case "+":
		// Check for overflow in addition
		if (val2 > 0 && val1 > 9223372036854775807-val2) || (val2 < 0 && val1 < -9223372036854775808-val2) {
			return
		}
		result = val1 + val2
	case "-":
		// Check for overflow in subtraction
		if (val2 < 0 && val1 > 9223372036854775807+val2) || (val2 > 0 && val1 < -9223372036854775808+val2) {
			return
		}
		result = val1 - val2
	case "*":
		// Check for overflow in multiplication
		if val1 != 0 && val2 != 0 {
			if val1 > 0 && val2 > 0 && val1 > 9223372036854775807/val2 {
				return
			}
			if val1 > 0 && val2 < 0 && val2 < -9223372036854775808/val1 {
				return
			}
			if val1 < 0 && val2 > 0 && val1 < -9223372036854775808/val2 {
				return
			}
			if val1 < 0 && val2 < 0 && val1 < 9223372036854775807/val2 {
				return
			}
		}
		result = val1 * val2
	case "/":
		// Check for division by zero
		if val2 == 0 {
			fmt.Println("No division by 0")
			return
		}
		// Check for overflow (most negative number / -1)
		if val1 == -9223372036854775808 && val2 == -1 {
			return
		}
		result = val1 / val2
	case "%":
		// Check for modulo by zero
		if val2 == 0 {
			fmt.Println("No modulo by 0")
			return
		}
		result = val1 % val2
	default:
		// Invalid operator
		return
	}

	fmt.Println(result)
}
