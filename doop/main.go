package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 4 {
		return
	}

	// Parse operands
	aStr, op, bStr := os.Args[1], os.Args[2], os.Args[3]
	a, err1 := strconv.ParseInt(aStr, 10, 64)
	b, err2 := strconv.ParseInt(bStr, 10, 64)

	if err1 != nil || err2 != nil {
		return
	}

	var result int64
	switch op {
	case "+":
		if (b > 0 && a > math.MaxInt64-b) || (b < 0 && a < math.MinInt64-b) {
			return
		}
		result = a + b
	case "-":
		if (b < 0 && a > math.MaxInt64+b) || (b > 0 && a < math.MinInt64+b) {
			return
		}
		result = a - b
	case "*":
		if a != 0 && b != 0 && (a > math.MaxInt64/b || a < math.MinInt64/b) {
			return
		}
		result = a * b
	case "/":
		if b == 0 {
			fmt.Println("No division by 0")
			return
		}
		result = a / b
	case "%":
		if b == 0 {
			fmt.Println("No modulo by 0")
			return
		}
		result = a % b
	default:
		// Invalid operator
		return
	}

	fmt.Println(result)
}
