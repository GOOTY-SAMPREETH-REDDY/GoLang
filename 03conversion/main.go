package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	var reader = bufio.NewReader(os.Stdin)
	fmt.Println("Enter the rating:")
	input,_:=reader.ReadString('\n');
	fmt.Println("The rating is:",input);
	numRating,err:=strconv.ParseFloat(strings.TrimSpace(input),64);
	if(err!=nil){
		fmt.Println(err);
	}else{
		fmt.Println("The rating is:",numRating);
	}
}