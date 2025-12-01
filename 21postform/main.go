package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url" // Import the net/url package
)

func main() {
	performPostForm()
}

func performPostForm() {
	urlStr := "https://httpbin.org/post" 
	data := url.Values{} 
	data.Add("name", "Sampreeth")
	data.Add("email", "Sampreeth@123")
	resp, _ := http.PostForm(urlStr, data)
	content, _ := io.ReadAll(resp.Body)
	fmt.Println(string(content))
	defer resp.Body.Close()
}