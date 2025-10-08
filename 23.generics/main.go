package main

import (
	"fmt"
)

func main() {
	fmt.Println(addT(5, 0.7))


}

// // Type Constraints
// func addT[T int | float64](a, b T) T {
// 	return a + b
// }

// Type constraints with interface
func addT[T myNumbers](a, b T) T {
	return a + b
}

// Interface
type myNumbers interface {
	int | float64
}

// Type Alias & underlying Type Constraints
type myAlias int

// // Package Constraints
// type myNumbers interface {
// 	constraints.Integer | constraints.Float
// }
