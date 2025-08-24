package main

import "fmt"

func main() {
	var fruitList [4]string
	fruitList[0] = "apple"
	fruitList[1] = "banana"
	fruitList[3] = "mango"
	fmt.Println("Fruits list is:", fruitList)
	fmt.Println("Fruits list is:", len(fruitList))
	var vegList =[3]string{"potato","beans","mushroom"};
	fmt.Println("Veg list is:",vegList)
}