package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	r := mux.NewRouter()
	r.HandleFunc("/x", HomeHandler).Methods(http.MethodGet)
	log.Fatal(http.ListenAndServe(":9090", r))
	fmt.Println("Started at port 9090")
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte(`<div>Hello</div>`))
}
