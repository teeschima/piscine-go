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

	aStr := os.Args[1]
	op := os.Args[2]
	bStr := os.Args[3]

	a, errA := strconv.ParseInt(aStr, 10, 64)
	b, errB := strconv.ParseInt(bStr, 10, 64)

	if errA != nil || errB != nil {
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
		if a != 0 && (b > math.MaxInt64/a || b < math.MinInt64/a) {
			return
		}
		result = a * b
	case "/":
		if b == 0 {
			fmt.Println("No division by 0")
			return
		}
		// special overflow case: MinInt64 / -1
		if a == math.MinInt64 && b == -1 {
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
		return
	}

	fmt.Println(result)
}
