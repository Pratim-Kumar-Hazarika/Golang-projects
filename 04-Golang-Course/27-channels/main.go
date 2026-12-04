package main

import (
	"fmt"
	"sync"
)

func main() {

	myCn := make(chan int, 1)
	wg := &sync.WaitGroup{}
	wg.Add(2)

	///Recieve only
	go func(cn <-chan int, wgg *sync.WaitGroup) {
		val, isChannelOpen := <-cn

		fmt.Println(isChannelOpen)
		fmt.Println(val)
		fmt.Println(<-cn)
		fmt.Println(<-cn)

		wgg.Done()
	}(myCn, wg)

	///send only
	go func(cn chan<- int, wgg *sync.WaitGroup) {
		close(cn)
		// cn <- 5
		// cn <- 66

		wgg.Done()
	}(myCn, wg)

	wg.Wait()
}
