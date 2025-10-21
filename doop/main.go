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

	aStr, op, bStr := os.Args[1], os.Args[2], os.Args[3]

	a, err1 := strconv.ParseInt(aStr, 10, 64)
	b, err2 := strconv.ParseInt(bStr, 10, 64)

	if err1 != nil || err2 != nil {
		return
	}

	switch op {
	case "+":
		if (b > 0 && a > math.MaxInt64-b) || (b < 0 && a < math.MinInt64-b) {
			return // Overflow
		}
		fmt.Println(a + b)
	case "-":
		if (b < 0 && a > math.MaxInt64+b) || (b > 0 && a < math.MinInt64+b) {
			return // Overflow
		}
		fmt.Println(a - b)
	case "*":
		if a != 0 && (b > math.MaxInt64/a || b < math.MinInt64/a) {
			return // Overflow
		}
		fmt.Println(a * b)
	case "/":
		if b == 0 {
			fmt.Println("No division by 0")
			return
		}
		fmt.Println(a / b)
	case "%":
		if b == 0 {
			fmt.Println("No modulo by 0")
			return
		}
		fmt.Println(a % b)
	default:
		return // Invalid operator
	}
}
