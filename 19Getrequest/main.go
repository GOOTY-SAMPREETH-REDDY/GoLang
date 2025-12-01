package main

import (
	"fmt"
	"io"
	"net/http"
)

func main() {
	performGetRequest("https://dummyjson.com/test")
}

func performGetRequest(url string) {
	//Perform Get Request Here
	res, err := http.Get(url)
	if err != nil {
		panic(err)
	}
	defer res.Body.Close()
	fmt.Printf("Response type is: %T\n", res)
	fmt.Println("Status code:", res.StatusCode)
	content,_:=io.ReadAll(res.Body)
	fmt.Println(res.Body);
	fmt.Println(string(content))
}