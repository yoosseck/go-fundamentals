package main

import "fmt"

type person struct {
	first string
	last string
	age int
}

type secretAgent struct {
	person
	ltk bool
}

func main(){

	// Embedded Structs
	sa1 := secretAgent{
		person: person{
			first: "James",
			last: "Bond",
			age: 32,
		},
		ltk: true,
	}
	

	p2 := person{
		first: "Jenny",
		last: "Moneypeney",
		age: 27,
	}

	fmt.Println(sa1)
	fmt.Println(p2)

	fmt.Printf("%T \t %#v \n", sa1, sa1)
	fmt.Printf("%T \t %#v \n", p2, p2)

	fmt.Println(sa1.first)
	fmt.Println(sa1.last) 
	fmt.Println(sa1.age) 
	fmt.Println(sa1.ltk) 
	fmt.Println(sa1.person)
	fmt.Println(p2.first, p2.last, p2.age)

	// Anonymous Structs
	p1 := struct {
		first string
		last string
		age int
	}{
		first: "James",
		last: "Bond",
		age: 32,
	}

		fmt.Printf("%T \t %#v \n", p1, p1)
		fmt.Printf("%T \t %#v \n", p2, p2)

}