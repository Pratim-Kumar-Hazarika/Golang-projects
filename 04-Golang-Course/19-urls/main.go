package main

import (
	"fmt"
	"net/url"
)

const domain = "https://www.pratim.tech:3000/learn?courses=js&id=2"

func main() {
	fmt.Println("Welcome to urls in golang")

	result, _ := url.Parse(domain)
	fmt.Println(result.Scheme)
	fmt.Println(result.Port())
	fmt.Println(result.Path)
	fmt.Println(result.Query())

	qparams := result.Query()

	fmt.Println(qparams["id"])

	for _, val := range result.Query() {
		fmt.Println(val)
	}

	partsofurl := &url.URL{
		Scheme:   "https",
		Path:     "/test",
		Host:     "www.pratim.tech",
		RawQuery: "courses=google",
	}

	fmt.Println(partsofurl)
}
