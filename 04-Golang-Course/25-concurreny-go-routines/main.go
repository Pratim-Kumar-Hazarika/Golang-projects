package main

import (
	"fmt"
	"net/http"
	"sync"
)

var wg sync.WaitGroup
var mutex sync.Mutex

var signals []string

func main() {
	fmt.Println("Welcome to concurrency and go routine")

	websites := []string{
		"https://www.google.com",
		"https://pratim.tech",
		"https://www.microsoft.com",
		"https://www.fb.com",
	}

	for _, i := range websites {
		go enpoints(i)
		wg.Add(1)
	}

	wg.Wait()

	fmt.Println(signals)
}

func enpoints(x string) {

	defer wg.Done()

	res, err := http.Get(x)

	if err != nil {
		fmt.Println("Error occured")
	} else {
		mutex.Lock()
		signals = append(signals, x)
		mutex.Unlock()
		fmt.Println("%d ------ website ---- %s", res.StatusCode, x)
	}

}
