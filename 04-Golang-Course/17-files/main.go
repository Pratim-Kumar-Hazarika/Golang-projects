package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	fmt.Println("Welcome to files in golang")
	content := "Yhis is the file content"

	file, err := os.Create("./mytest.text")
	handleErr(err)

	length, err := io.WriteString(file, content)
	handleErr(err)
	fmt.Println(length)
	defer file.Close()

	readFile("./mytest.text")
}

func readFile(filepath string) {
	databyte, err := os.ReadFile(filepath)
	handleErr(err)
	fmt.Println(databyte)

	fmt.Println(string(databyte))
}

func handleErr(err error) {
	if err != nil {
		panic(err)
	}
}
