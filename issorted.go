package main

import "fmt"

// IsSorted returns true if the slice a is sorted according to function f.
func IsSorted(f func(a, b int) int, a []int) bool {
	for i := 1; i < len(a); i++ {
		// if a[i-1] > a[i], then f(a[i-1], a[i]) > 0, which means not sorted ascending
		if f(a[i-1], a[i]) > 0 {
			return false
		}
	}
	return true
}

// Example comparator function for ascending order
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
