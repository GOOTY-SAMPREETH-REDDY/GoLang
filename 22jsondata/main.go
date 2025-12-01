package main

import (
	"encoding/json"
	"fmt"
)

type course struct {
	Name     string `json:"coursename"`
	Price    int
	Platform string
	Password string `json:"-"`
	Tags     []string
}

func main() {
	fmt.Println("json data in golang")
	courses:=[]course{
		{"reactJs",789,"udemy","1234",[]string{"react"}},
		{"nodeJs",500,"coursera","134",[]string{"javascript"}},
		{"vueJs",200,"namaste","12",[]string{"golang"}},
	}
	
	//package this data as json data
	finalJson,_:=json.MarshalIndent(courses,"","\t")
	fmt.Println(string(finalJson))
	//Hello world
	type Person struct{
		Name string `json:"name"`
		Age int	`json:"age"`
	}
	p1:=Person{"Sampreeth",21};
	fmt.Println(p1)
	data,_:=json.Marshal(p1)
	fmt.Println(string(data))

	//Decode json
	var personData Person;
	_=json.Unmarshal(data,&personData);
	fmt.Println("Decoding json data",personData);
}