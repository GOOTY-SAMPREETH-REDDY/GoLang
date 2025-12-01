package main

import "fmt"

func main(){
	fmt.Println("loop in go language")
	days:=[]string{"Sunday","Tuesday","Wednesday","Thursday","Friday","Saturday"}
	// for i:=1;i<len(days);i++{
	// 	fmt.Println(days[i])
	// }
	//2nd way
	// for i:=range days{
	// 	fmt.Println(days[i])
	// }
	//3rd way 
	for index,day:=range days{
		fmt.Printf("index is %v and day is %v\n",index,day)
	}
}