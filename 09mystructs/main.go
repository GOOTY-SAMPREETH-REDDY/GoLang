package main

import "fmt"

//No inheritance or superclass
type User struct {
	Name   string
	Email  string
	Status bool
	Age    int
}

func main() {
	fmt.Println("structs in go language")
	// Creating a struct instance(order matters)
	sampreeth:=User{"Sampreeth","Sampreeth@123",true,21}
	fmt.Println(sampreeth)
	fmt.Println(sampreeth.Email) //Accessing a struct field
}

