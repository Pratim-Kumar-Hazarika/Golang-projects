package main

import (
	"fmt"
	"sync"
	"time"
)

type Message struct {
	Chats []string
	Names []string
}

func main() {
	x := time.Now()
	// id := getUsername("Pratim")
	// println(id)
	wg := &sync.WaitGroup{}
	wg.Add(2)
	ch := make(chan *Message, 2)
	go getUserChats(ch, wg)
	go getUserNames(ch, wg)

	wg.Wait()
	close(ch)

	// fmt.Println("Chats and name", chats, names)
	for x := range ch {
		fmt.Println("______00____", x)
	}
	fmt.Println("==Time===", time.Since(x))

}

func getUserChats(ch chan<- *Message, wg *sync.WaitGroup) {
	time.Sleep(time.Second * 2)
	defer wg.Done()
	ch <- &Message{
		Chats: []string{
			"Hey",
			"How",
			"Lol",
		},
	}

}

func getUserNames(ch chan<- *Message, wg *sync.WaitGroup) {
	time.Sleep(time.Second * 2)
	defer wg.Done()
	ch <- &Message{
		Names: []string{
			"Pratim",
			"John",
			"Elon",
		},
	}

}

func getUsername(id string) string {
	time.Sleep(time.Second * 3)
	return id

}
