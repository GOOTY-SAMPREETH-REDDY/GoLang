package main

import "fmt"

func main(){
	// defer fmt.Println("world")// this will be executed last after last line of the function
	defer fmt.Println("one")
	defer fmt.Println("two")
	defer fmt.Println("three")// follows LIFO order
	fmt.Println("hello")
	/**
	First defer fmt.Println("outside defer 1") → goes onto the stack.
	Then, each loop iteration adds its own defer fmt.Println("inside defer", i).
	Finally, defer fmt.Println("outside defer 2") goes on top.
	**/
    defer fmt.Println("outside defer 1")

    for i := 1; i <= 3; i++ {
        defer fmt.Println("inside defer", i)
    }

    defer fmt.Println("outside defer 2")

}
