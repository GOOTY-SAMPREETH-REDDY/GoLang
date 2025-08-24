package main

import (
	"fmt"
	"time"
)

func main() {
	presenttime := time.Now()
	fmt.Println(presenttime.Format("01-02-2006 Monday"))
	createdDate:=time.Date(2020,time.October,12,0,0,0,0,time.UTC);
	fmt.Println("current date is:",createdDate);
	fmt.Println("current formatted date is:",createdDate.Format("01-02-2006 Monday"))
}