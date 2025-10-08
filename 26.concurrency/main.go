package main

import (
	"fmt"
	"runtime"
	"sync"
)

// Declare WaitGroup
var wg sync.WaitGroup

func main() {	

	fmt.Println("OS\t", runtime.GOOS)
	fmt.Println("ARCH\t", runtime.GOARCH)
	fmt.Println("CPUs\t", runtime.NumCPU())
	fmt.Println("Goroutines\t", runtime.NumGoroutine())
	

	wg.Add(2)
	go foo()
	go bar()

	// wait for running goroutines until complete before the main exits
	wg.Wait()
	fmt.Println("CPUs\t", runtime.NumCPU())
	fmt.Println("Goroutines\t", runtime.NumGoroutine())


}

func foo() {
	for i := 0; i < 200; i++ {
		fmt.Println("foo: ", i)
	}
	fmt.Println("foo done")
	wg.Done()
}

func bar() {
	for i := 200; i < 400; i++ {
		fmt.Println("bar: ", i)
	}
	fmt.Println("bar done")
	wg.Done()
}