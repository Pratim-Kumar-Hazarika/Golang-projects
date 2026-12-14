package main

import "fmt"

// write a program that prints numbers from 1 to 10 using two go routines
func main() {

	oddch := make(chan bool)
	evench := make(chan bool)
	donech := make(chan bool)

	go func() {
		for i := 1; i <= 9; i += 2 {
			<-oddch
			fmt.Println(i)
			evench <- true
		}
	}()

	go func() {
		for i := 2; i <= 10; i += 2 {
			<-evench
			fmt.Println(i)
			if i == 10 {
				donech <- true
				return
			}
			oddch <- true
		}
	}()
	oddch <- true

	<-donech

}
