package main

import "fmt"

// main function will executed automatically
// when the program starts no need to call explicitly
func main(){
	fmt.Println("main function in go language")
	greeter()
	result:=add(3,4)
	fmt.Println(result)
	prores:=proAdder(2,5,8);
	fmt.Println(prores)
}

func proAdder(values ...int) int{
	total:=0
	for _,v:=range values{
		total+=v
	}
	return total
}

func add(a int,b int) int{
	return a+b
}

func greeter(){
	fmt.Println("hello")
}