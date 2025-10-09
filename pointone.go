package piscine

import "fmt"

// PointOne takes a pointer to an int and sets its value to 1
func PointOne(n *int) {
	*n = 1
}

func main() {
	n := 0
	PointOne(&n)
	fmt.Println(n)
}
