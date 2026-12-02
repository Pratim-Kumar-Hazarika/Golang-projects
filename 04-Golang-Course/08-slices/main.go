package main

import "fmt"

func main() {

	// var fruitList = []string{"Apple", "Mango", "Peach"}
	// fruitList = append(fruitList, "Stawbeery")

	// fmt.Println(fruitList)

	// fruitList = fruitList[1:3] ///start from positition 1 ( ranges are non inclusive)
	// fmt.Println("_----__", fruitList)

	// fruitList = append(fruitList[:3])
	// fmt.Println("_-++++---__", fruitList)

	highscores := make([]int, 4)

	highscores[0] = 123
	highscores[1] = 55
	highscores[2] = 89
	highscores[3] = 678

	// highscores[5] = 678 this failes

	// fmt.Println("Highscores", highscores)
	// highscores = append(highscores, 99, 222, 999) //realocates memory...
	// fmt.Println("Highscores====", highscores)

	///remove values form slice based on index...

	courses := []string{"Js", "Nodejs", "kafka", "RabbitMq", "Redis"}
	fmt.Println(courses)
	///remove kafka - index is 2
	index := 2

	courses = append(courses[:index], courses[index+1:]...)
	fmt.Println("-----------")
	fmt.Println(courses)

}
