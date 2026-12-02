package main

import "fmt"

func main() {

	var fruitList [4]string

	fruitList[0] = "Pineapple"
	fruitList[1] = "apple"
	fruitList[3] = "stawbeery"

	fmt.Println(fruitList)
	fmt.Println(len(fruitList))

	var veglist = [5]string{"apple", "pineaple"}
	fmt.Println(veglist)
}
