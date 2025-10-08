package main

import "fmt"

func main() {
	eve := make(chan int)
	odd := make(chan int)
	quit := make(chan int)

	// send
	go send_channels(eve, odd, quit)

	// receive
	receive_channels(eve, odd, quit)
}

func send_channels(e, o, q chan<- int) {
	for i := 0; i < 100; i++ {
		if i%2 == 0 {
			e <- i
		} else {
			o <- i
		}
	}
	close(e)
	close(o)
	q <- 0
}

func receive_channels(e, o, q <-chan int) {
	for {
		select {
		case v := <-e:
			fmt.Println("from the eve channel:", v)
		case o := <-o:
			fmt.Println("from the odd channel:", o)
		case q := <-q:
			fmt.Println("from the quit channel:", q)
			return 
		}
	}

}