package main

import "fmt"

func main() {
	even := make(chan int)
	odd := make(chan int)
	quit := make(chan int)

	fmt.Println("About to proceed with the first.")

	go send_channels_here(even, odd, quit)

	receive_channels_here(even, odd, quit)

	fmt.Println("About to proceed with the second.")

	c := make(chan int)
	go func() {
		c <- 5
		close(c)
	}()

	v, ok := <-c

	fmt.Println(v, ok)
	fmt.Println(c)

	v, ok = <-c
	
	fmt.Println(v, ok)
	fmt.Println(c)
	

	fmt.Println("About to exit.")
}

func send_channels_here(even, odd, quit chan<- int) {
	for i := 0; i < 10; i++ {
		if i%2 == 0 {
			even <- i
		} else {
			odd <- i
		}
	}
	close(even)
	close(odd)
	close(quit)
}

func receive_channels_here(even, odd, quit <-chan int) {
	for {
		select {
		case v := <-even:
			fmt.Println("Even channel:", v)
		case v := <-odd:
			fmt.Println("Odd channel:", v)
		case i, ok := <-quit:
			if !ok {
				fmt.Println("from comma ok", i, ok)
				return
			} else {
				fmt.Println("from comma ok", i, ok)
				return
			}
		}
	}
}