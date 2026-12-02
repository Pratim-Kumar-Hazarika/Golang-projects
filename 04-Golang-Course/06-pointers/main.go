package main

import "fmt"

func main() {
	myNumber := 25

	var ptr = &myNumber //reference

	fmt.Println("---", ptr)     ////memeory address
	fmt.Println("------", *ptr) ///holds the value

	fmt.Println(*ptr + 10)
}
