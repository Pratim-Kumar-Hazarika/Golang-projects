package main

import (
	"fmt"
	"io"
	"net/http"
)

const url = "https://www.pratim.tech/"

func main() {
	response, err := http.Get(url)
	if err != nil {
		panic(err)
	}

	defer response.Body.Close()

	dataByte, err := io.ReadAll(response.Body)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(dataByte))
}
