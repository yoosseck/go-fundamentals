package main

import (
	"fmt"
)

func main() {
	fmt.Println("Hello World🫡")

	adams := 42
	fmt.Printf("42 as binary, %b \n", adams)
	fmt.Printf("42 as hexadecimal, %x \n", adams)

	// print these values as both binary & hexadecimal
	a, b, c, d, e, f := 0, 1, 2, 3, 4, 5

	fmt.Printf("%v \t %b \t %#X \n", a, a, a)
	fmt.Printf("%v \t %b \t %#X \n", b, b, b)
	fmt.Printf("%v \t %b \t %#X \n", c, c, c)
	fmt.Printf("%v \t %b \t %#X \n", d, d, d)
	fmt.Printf("%v \t %b \t %#X \n", e, e, e)
	fmt.Printf("%v \t %b \t %#X \n", f, f, f)

	g, h, i, j, k, l := 15, 16, 17, 18, 19, 20

	fmt.Printf("%v \t %b \t %#X \n", g, g, g)
	fmt.Printf("%v \t %b \t %#X \n", h, h, h)
	fmt.Printf("%v \t %b \t %#X \n", i, i, i)
	fmt.Printf("%v \t %b \t %#X \n", j, j, j)
	fmt.Printf("%v \t %b \t %#X \n", k, k, k)
	fmt.Printf("%v \t %b \t %#X \n", l, l, l)

	m, n, o, p, q, r := 50, 100, 300, 1000, 2500, 4500

	fmt.Printf("%v \t %b \t %#X \n", m, m, m)
	fmt.Printf("%v \t %b \t %#X \n", n, n, n)
	fmt.Printf("%v \t %b \t %#X \n", o, o, o)
	fmt.Printf("%v \t %b \t %#X \n", p, p, p)
	fmt.Printf("%v \t %b \t %#X \n", q, q, q)
	fmt.Printf("%v \t %b \t %#X \n", r, r, r)

	// bit-shifting

	fmt.Printf("%d \t %b\n", 1, 1)
	fmt.Printf("%d \t %b\n", 1<<1, 1<<1)
	fmt.Printf("%d \t %b\n", 1<<2, 1<<2)
	fmt.Printf("%d \t %b\n", 1<<3, 1<<3)
	fmt.Printf("%d \t %b\n", 1<<4, 1<<4)
	fmt.Printf("%d \t %b\n", 1<<5, 1<<5)
	fmt.Printf("%d \t %b\n", 1<<6, 1<<6)
	fmt.Printf("%d \t %b\n", 1<<7, 1<<7)

}
