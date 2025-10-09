package main

import "fmt"

func main() {
	num := 42
	fmt.Println("Before:", num) // Output: Before: 42

	PointOne(&num)
	fmt.Println("After:", num) // Output: After: 1
}
