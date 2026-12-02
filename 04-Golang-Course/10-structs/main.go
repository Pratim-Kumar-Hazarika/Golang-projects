package main

import "fmt"

type User struct {
	Name    string
	Age     int
	IsAlive bool
}

func main() {
	pratim := User{"Pratim", 27, true}

	fmt.Println(pratim)

	fmt.Printf("%+v\n", pratim)
}
