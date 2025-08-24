package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	fmt.Println("welcome");
	reader:=bufio.NewReader(os.Stdin);
	fmt.Print("Enter the text:");
	text,_:=reader.ReadString('\n');//comma ok comma err syntax
	fmt.Println("You entered:",text);
}