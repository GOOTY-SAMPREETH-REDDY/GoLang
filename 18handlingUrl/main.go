package main

import (
	"fmt"
	"net/url"
)

func main(){
	fmt.Println("handlingUrl")
	 rawurl:="https://jsonplaceholder.typicode.com/posts?index=1"
	result,_:=url.Parse(rawurl)
	fmt.Println(result.Scheme)
	fmt.Println(result.RawQuery)
	fmt.Println(result.Path)
	qparams:=result.Query()
	fmt.Println(qparams["index"])
}