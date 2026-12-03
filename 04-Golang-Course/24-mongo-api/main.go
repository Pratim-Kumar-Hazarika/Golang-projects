package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/pratim-kumar-hazarika/mongoapi/router"
)

func main() {
	fmt.Println("Mongo Db Api")
	r := router.Router()
	fmt.Println("Server is starting uppp")
	log.Fatal(http.ListenAndServe(":8888", r))
	fmt.Println("Listenting at port :8888")
}
