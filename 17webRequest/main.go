package main

import (
	"fmt"
	"io"
	"net/http"
)
func main() {
	fmt.Println("web request in go language")
	url:="https://jsonplaceholder.typicode.com/posts/1"
	resp,err:=http.Get(url)
	if err!=nil{
		panic(err)
	}
	fmt.Printf("Response type is: %T\n",resp)
	fmt.Println("Status code:",resp)
	dataBytes,err:=io.ReadAll(resp.Body)
	fmt.Println(resp);
	fmt.Println(resp.Body)
	if err!=nil{
		panic(err)
	}
	content:=string(dataBytes)
	fmt.Println(content)
	resp.Body.Close()
}