package main

import (
	"fmt"
	"sort"
)

func main() {
	fruitList := []string{"apple", "guava"}
	fmt.Printf("Fruits list is:%T\n", fruitList)
	fmt.Println("Fruits list is:", fruitList)
	fruitList=append(fruitList,"banana","mango")
	fmt.Println("Fruits list is:", fruitList)
	fmt.Println(len(fruitList))
	fruitList=append(fruitList[1:3])
	fmt.Println("Fruits list is:", fruitList)
	//Another way of creating slices
	fruitList2 := make([]string,4);
	fruitList2[0] = "apple"
	fruitList2[1] = "banana"
	fruitList2[3] = "mango"
	fmt.Println("Fruits list 2 is:", fruitList2)
	// fruitList2[4]="orange"//error
	fruitList2=append(fruitList2, "orange")
	fmt.Println("Fruits list 2 is:", fruitList2)
	sort.Strings(fruitList2)//sorts the slice in ascending order
	//how to remove a value from slices based on index
	names:=[]string{"sampreeth","rahul","virat","rohit"};
	fmt.Println(names);
	index:=2;
	names=append(names[:index],names[index+1:]...);
	fmt.Println(names);
	
}