package main

import "fmt"

type person struct {
	first string
}

func (p person) speak() {
	fmt.Println("I am", p.first)
}

func main() {

	// Variadic Parameters
	nums := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	var sum int = sum(nums...)
	fmt.Println(sum)

	// Defer keyword
	defer foo()
	bar()

	// Methods
	p1 := person{
		first: "James",
	}

	p2 := person{
		first: "Jimmy",
	}

	p1.speak()
	p2.speak()

	
}

func foo() {
	fmt.Println("foo")
}

func bar() {
	fmt.Println("bar")
}

func sum(ii ...int) int {
	fmt.Println(ii)
	fmt.Printf("%T\n", ii)

	n := 0

	for _, v := range ii {
		n += v
	}

	return n
}