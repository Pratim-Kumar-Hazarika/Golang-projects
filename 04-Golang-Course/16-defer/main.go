package main

import "fmt"

func main() {
	defer fmt.Println("1+++")
	defer fmt.Println("2+++")
	fmt.Println("Hello")
	myDefer()
}

func myDefer() {
	for i := 0; i < 5; i++ {
		defer fmt.Println(i)
	}
}

///works as LIFO
//last in first out
//queue 1, 2
///hello -> 2 ->1
