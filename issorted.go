package main

import (
	"fmt"
)

// IsSorted checks whether the slice is sorted based on the comparison function f.
func IsSorted(f func(a, b int) int, a []int) bool {
	for i := 0; i < len(a)-1; i++ {
		if f(a[i], a[i+1]) > 0 {
			return false
		}
	}
	return true
}

// f is a comparison function:
// Returns positive if a > b, 0 if a == b, negative if a < b
func f(a, b int) int {
	return a - b
}

func main() {
	a1 := []int{0, 1, 2, 3, 4, 5}
	a2 := []int{0, 2, 1, 3}

	result1 := IsSorted(f, a1)
	result2 := IsSorted(f, a2)

	fmt.Println(result1) // true
	fmt.Println(result2) // false
}
