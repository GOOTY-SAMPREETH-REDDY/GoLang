package main

import (
	"fmt"
	"math/rand"
)

func main() {
	fmt.Println("switch case in go language");
	diceNumber:= rand.Intn(6)+1;//1 to 6
	switch diceNumber{
	case 1:
		fmt.Println("dice value is 1 and you can open");
	case 2:
		fmt.Println("dice value is 2 and you can move 2 step forward");
		fallthrough
	case 3:
		fmt.Println("dice value is 3 and you can move 3 step forward");
	case 4:
		fmt.Println("dice value is 4 and you can move 4 step forward");
	case 5:
		fmt.Println("dice value is 5 and you can move 5 step forward");
	case 6:
		fmt.Println("dice value is 6 and you can move 6 step forward");
	}
}