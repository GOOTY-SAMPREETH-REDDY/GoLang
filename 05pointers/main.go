package main

import "fmt"

func main() {
	var ptr *int
	num := 23
	ptr = &num
	fmt.Println(ptr)
	fmt.Println(*ptr)
}