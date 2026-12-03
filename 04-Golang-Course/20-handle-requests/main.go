package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

func main() {
	// PerformGetRequest()
	// PostRequest()
	PostFormRequest()
}

func PerformGetRequest() {
	const myurl = "http://localhost:8000/get"

	response, err := http.Get(myurl)
	if err != nil {
		panic(err)
	}
	// databyte, err := io.ReadAll(response.Body)
	// fmt.Println(string(databyte))

	var x strings.Builder

	content, err := io.ReadAll(response.Body)
	dataByte, err := x.Write(content)
	fmt.Println(dataByte)
	fmt.Println(x.String())

	defer response.Body.Close()

}

func PostRequest() {

	const myurl = "http://localhost:8000/post"

	requestBody := strings.NewReader(`
		{
			"course":"pratim",
			"enginner":"google"
		}
	`)
	response, err := http.Post(myurl, "application/json", requestBody)
	if err != nil {
		panic(err)
	}

	defer response.Body.Close()

	dataByte, err := io.ReadAll(response.Body)
	fmt.Println(string(dataByte))

}

func PostFormRequest() {
	const myurl = "http://localhost:8000/postform"

	data := url.Values{}
	data.Add("firstName", "Pratim")
	data.Add("lastname", "hazarika")

	response, err := http.PostForm(myurl, data)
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
