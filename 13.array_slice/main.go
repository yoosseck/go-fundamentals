package main

import "fmt"

func main() {

	// Arrays
	// array literal
	a := [3]int{42, 43, 44}
	fmt.Println("Array a, ", a)

	b := [...]string{"String Array b, ", "Hello", "Gophers!"}
	fmt.Println((b))

	var c [2]int
	c[0] = 7
	c[1] = 8
	fmt.Println("Array c, ", c)

	fmt.Printf("%T\n", a)
	fmt.Printf("%T\n", c)

	// c = a
	// # command-line-arguments
	// .\main.go:22:6: cannot use a (variable of type [3]int) as [2]int value in assignment

	xs := []string{"Almond Biscotti Cafe", "Banaan Pudding", "Balsamic Strawberry"}
	fmt.Println(xs)
	fmt.Printf("%T\n", xs)

	// blank identifier to not use a returned value
	for _, v := range xs {
		fmt.Printf("%v\n", v)
	}

	fmt.Printf("\n")
	fmt.Println(xs[0])
	fmt.Println(xs[1])
	fmt.Println(xs[2])

	fmt.Printf("\n")
	fmt.Println(len(xs))

	for i:=0; i<len(xs); i++ {
		fmt.Println(xs[i])
	}

	// Append

	xi := []int{0, 1, 2, 3, 4, 5}
	fmt.Println(xi)
	fmt.Print("\n")
	// varadic parameter
	xi = append(xi, 6, 7, 8, 9)
	fmt.Println(xi)
	fmt.Printf("\n")

	// Slice a slice

	// [inclusive:exclusive]
	fmt.Printf("xi - %#v\n", xi[0:4])
	fmt.Printf("\n")
	
	// [:exclusive]
	fmt.Printf("xi - %#v\n", xi[:7])
	fmt.Printf("\n")

	// [inclusive:]
	fmt.Printf("xi - %#v\n", xi[4:])
	fmt.Printf("\n")

	// [inclusive:]
	fmt.Printf("xi - %#v\n", xi[:])
	fmt.Printf("\n")

	// Delete from a slice
	xi = append(xi[:4], xi[5:]...)
	fmt.Printf("xi - %#v\n", xi)

	// Make a slice
	xiMake := make([]int, 0, 10)
	fmt.Println(xiMake)
	fmt.Println(len(xiMake))
	fmt.Println(cap(xiMake))
	xiMake = append(xiMake, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9)
	fmt.Println(xiMake)
	xiMake = append(xiMake, 10, 11, 12, 13, 14)
	fmt.Println(xiMake)

	// Multidimensional slices
	jb := []string{"James", "Bond", "Martii", "Chocolate"}
	jm := []string{"Jenny", "Moneypenny", "Guiness", "Wolverine Tracks"}
	fmt.Println(jb)
	fmt.Println(jm)

	xxs := [][]string{jb, jm}
	fmt.Println(xxs)

	// Slice internals & underlying array
	sliceA := []int{0, 1, 2, 3, 4, 5}
	sliceB := sliceA

	fmt.Println("sliceA: ", sliceA)
	fmt.Println("sliceB: ", sliceB)

	sliceA[0] = 7

	fmt.Println("sliceA: ", sliceA)
	fmt.Println("sliceB: ", sliceB)


	sliceC := []int{0, 1, 2, 3, 4, 5}
	sliceD := make([]int, 6)
	copy(sliceD, sliceC)

	fmt.Println("sliceC: ", sliceC)
	fmt.Println("sliceD: ", sliceD)

	sliceC[0] = 7

	fmt.Println("sliceC: ", sliceC)
	fmt.Println("sliceD: ", sliceD)





}