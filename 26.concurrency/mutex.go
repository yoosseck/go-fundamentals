package main

import (
	"fmt"
	"runtime"
	"sync"
)

func main() {
	fmt.Println("CPUs: ", runtime.NumCPU())
	fmt.Println("Goroutines", runtime.NumGoroutine())

	counter := 0

	const gs = 100
	var wg sync.WaitGroup
	wg.Add(gs)

	var mutex sync.Mutex

	for i := 0; i < gs; i++ {
		go func() {
			mutex.Lock()
			v := counter

			// time.Sleep(time.Second)
			runtime.Gosched()
			v ++
			counter = v
			fmt.Println("Counter\t", counter)
			mutex.Unlock()
			wg.Done()
		}()
	}
	// This snippet causes a race condition!
	// for i := 0; i < gs; i++ {
	// 	go func() {
	// 		v := counter

	// 		// time.Sleep(time.Second)
	// 		runtime.Gosched()
	// 		v ++
	// 		counter = v
	// 		wg.Done()
	// 	}()
	// }

	wg.Wait()
	fmt.Println("Goroutines:", runtime.NumGoroutine())
	fmt.Println("count: ", counter )
	fmt.Println("Hello, guys")
}