package main

import "fmt"

func main() {

	langauges := make(map[string]string)
	langauges["js"] = "1"
	langauges["rs"] = "2"
	langauges["ts"] = "3"

	fmt.Println(langauges)

	delete(langauges, "rs")

	fmt.Println(langauges)
}
