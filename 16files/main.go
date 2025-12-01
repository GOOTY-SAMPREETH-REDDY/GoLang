package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	content := "file content"
	file, err := os.Create("file.txt")
	// if err != nil {
	// 	panic(err)
	// }
	checkNillErr(err)
	length, err := io.WriteString(file, content)
	checkNillErr(err)
	fmt.Println("wrote", length, "bytes")
	defer file.Close()
	readFile("./file.txt")
}

func readFile(filePath string){
	databyte,err:=os.ReadFile(filePath)
	checkNillErr(err)
	fmt.Println(string(databyte))
}

func checkNillErr(err error){
	if err!=nil{
		panic(err)
	}
}