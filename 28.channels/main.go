package main

import "fmt"

func main() {
	// no-buffer
	// channel := make(chan int)
	// buffer channel
	channel := make(<- chan int, 2)

	channel <- 42
	channel <- 43
	
	
	fmt.Println( <- channel)
	fmt.Println( <- channel)
	fmt.Println("-------")
	fmt.Printf("%T\n", channel)
}