package main

import "fmt"

func main() {
	x := 42
	fmt.Println("x:")
	fmt.Println(x)
	fmt.Println(&x)

	fmt.Printf("%v\t%T\n", &x, &x)

	y := &x
	fmt.Println("Declaring y(=address of x) and dereferencing it: ")
	fmt.Printf("%v\t%T\n", y, y)
	fmt.Println(*y)
	fmt.Println("Dereferencing the address of X")
	fmt.Println(*&x)

	fmt.Println("Modifying the value of address of y")
	*y = 43
	fmt.Println(x)
	fmt.Println(*y)

}