package main

import "fmt"
type User struct {
		Name   string
		Email  string
		Status bool
		Age    int
};

func (u User) display(){
	u.Name="renamed"
		fmt.Printf("Name is %v\n",u.Name)
	}

func main() {
	sampreeth := User{"Sampreeth", "Sampreeth@123", true, 21}
	fmt.Println(sampreeth)
	sampreeth.display()
	fmt.Println(sampreeth.Name)
}