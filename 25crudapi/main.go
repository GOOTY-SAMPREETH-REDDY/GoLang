package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type Todo struct{
	UserId int `json:"userId"`
	Title string `json:"title"`
	Completed bool  `json:"completed"`
}
func performGetRequest() {
	data,err:=http.Get("https://dummyjson.com/todos/1");
	if err!=nil{
		panic(err);
	}
	if data.StatusCode!=http.StatusOK{
		fmt.Println("Status code is not 200",data.Status);
		return ;
	}
	defer data.Body.Close();
	// body,_:=io.ReadAll(data.Body);
	// if err!=nil{
	// 	panic(err);
	// }
	// fmt.Println(string(body));
	// Instead of above lines we can do this
	

	var todo Todo
	err=json.NewDecoder(data.Body).Decode(&todo);
	fmt.Println(todo);
}

func performPostRequest(){
	todo:=Todo{
		UserId:1,
		Title:"Learn Golang",
		Completed:false,
	}
	jsonData,_:=json.Marshal(todo);
	//convert to json data to string
	jsonString:=string(jsonData);
	//convert kson string to reader
	jsonReader:=strings.NewReader(jsonString);
	res,_:=http.Post("https://jsonplaceholder.typicode.com/todos", "application/json",jsonReader);
	data,_:=io.ReadAll(res.Body);
	fmt.Println(string(data));
	defer res.Body.Close();
}

func updateRequest(){
	todo:=Todo{
		UserId:1,
		Title:"Learn Golang",
		Completed:false,
	}
	jsonData,_:=json.Marshal(todo)
	jsonString:=string(jsonData);
	jsonReader:=strings.NewReader(jsonString);
	req,_:=http.NewRequest(http.MethodPut,"https://jsonplaceholder.typicode.com/todos/1",jsonReader);
	req.Header.Set("Content-Type","application/json");
	client:=http.Client{};
	res,_:=client.Do(req);
	data,_:=io.ReadAll(res.Body);
	fmt.Println(string(data));
	defer res.Body.Close();
}

func DeleteTodo(id int) error {
	// Create DELETE request

	req, err := http.NewRequest(http.MethodDelete, "https://jsonplaceholder.typicode.com/todos/1", nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %v", err)
	}

	// Send request using HTTP client
	client := http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %v", err)
	}
	defer res.Body.Close()

	// Read response body
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %v", err)
	}

	// Print response (optional)
	fmt.Println("Response:", string(data))
	return nil
}


func main(){
	fmt.Println("Learning crud");
	// performGetRequest();
	// performPostRequest();
	// updateRequest();
	DeleteTodo();
}