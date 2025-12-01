package main

// func sayHello() {
// 	fmt.Println("Hello World")
// 	time.Sleep(1000 * time.Millisecond)
// }

// func sayHi() {
// 	fmt.Println("Hi")
// }

// func main() {
// 	fmt.Println("learning go routines")
// 	go sayHello()
// 	sayHi()
// 	time.Sleep(2000 * time.Millisecond)
// 	fmt.Println("Program End")
// }

import (
	"fmt"
	"time"
)

func runner1() {
    fmt.Print("\nI am first runner")
}

func runner2() {
    fmt.Print("\nI am second runner")
}

func execute() {
    go runner1()
    go runner2()

}

func main() {

    // Launching both the runners
    execute()
    time.Sleep(time.Second)
}