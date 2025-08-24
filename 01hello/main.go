package main

import "fmt"
const 	LoginToken string="1243" //public due to start letter is capital
func main() {
	fmt.Println("hello world");
	//Declaring (Creating) Variables
	var a int=5;
	fmt.Println(a);
	var b ="sampreeth"; //infered
	fmt.Println(b);
	c:=true; // := can be used only inside the functions
	fmt.Printf("variable type is %T",c);
	//default values
	var name string;
	fmt.Println("default value of string is",name);
	var num int;
	fmt.Println("default value of integer is",num);
	fmt.Println(LoginToken)
}

