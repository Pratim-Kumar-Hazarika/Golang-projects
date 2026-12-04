package main

import (
	"fmt"
	"sync"
)

func main() {
	values := []int{0}
	wg := &sync.WaitGroup{}
	mut := &sync.Mutex{}

	wg.Add(3)
	go func(wg *sync.WaitGroup, m *sync.Mutex) {
		fmt.Println("One", 1)
		m.Lock()
		values = append(values, 1)
		m.Unlock()
		wg.Done()
	}(wg, mut)

	go func(wg *sync.WaitGroup, m *sync.Mutex) {
		fmt.Println("Two", 2)
		m.Lock()
		values = append(values, 2)
		m.Unlock()
		wg.Done()
	}(wg, mut)

	go func(wg *sync.WaitGroup, m *sync.Mutex) {
		fmt.Println("Three", 3)
		m.Lock()
		values = append(values, 3)
		m.Unlock()
		wg.Done()
	}(wg, mut)

	wg.Wait()

	fmt.Println(values)
}
