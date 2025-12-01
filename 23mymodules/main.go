package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	fmt.Println("hello mod in go lang")
	r := mux.NewRouter()
	r.HandleFunc("/",serveHome).Methods("GET")
	log.Fatal(http.ListenAndServe(":8080",r));
}

func serveHome(w http.ResponseWriter,r *http.Request)  {
	w.Write([]byte("<h1>Home Page</h1>"))
}