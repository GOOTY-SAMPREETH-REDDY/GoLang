package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

func main() {
	performPostRequest()
}

func performPostRequest() {
	url := "https://httpbin.org/post"
	data:=strings.NewReader(`{"name":"Sampreeth","email":"Sampreeth@123"}`)
	resp, _ := http.Post(url, "application/json",data)
	content,_:=io.ReadAll(resp.Body)
	fmt.Println(string(content))
	defer resp.Body.Close()
}