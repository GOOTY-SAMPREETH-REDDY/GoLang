package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

type Course struct {
	CourseId    string  `json:"courseid"`
	CourseName  string  `json:"coursename"`
	CoursePrice int     `json:"price"`
	Author      *Author `json`
}

type Author struct {
	FirstName string `json:"firstname"`
	Website   string `json:"website"`
}

var courses []Course

func (c *Course) IsEmpty() bool {
	return   c.CourseName == ""
}

func main() {

}

//controllers-file
//serve home route

func serveHome(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("<h1>Hello</h1>"))
}

func getAllCourses(w http.ResponseWriter, r *http.Request){
	fmt.Println("Get All courses")
	w.Header().Set("content-type","application/json")
	json.NewEncoder(w).Encode(courses)
}


func getOneCourse(w http.ResponseWriter, r *http.Request){
	fmt.Println("Get One course")
	w.Header().Set("content-type","application/json")
	// grab id from request
	params := mux.Vars(r)

	//loop over the course and find the course that matches the id from the request
	for _,course:=range courses{
		if course.CourseId==params["id"]{
			json.NewEncoder(w).Encode(course)
			return 
		}
	}
	json.NewEncoder(w).Encode("course not found")
}

func createCourse(w http.ResponseWriter, r *http.Request){
	fmt.Println("Create One course")
	w.Header().Set("content-type","application/json")
	//what if:body is empty
	if r.Body==nil{
		json.NewEncoder(w).Encode("Please send some data")
	}
	// what if body={}
	//decode json to struct
	var course Course
	_=json.NewDecoder(r.Body).Decode(&course);
	if course.IsEmpty(){
		json.NewEncoder(w).Encode("No Data inside json")
		return
	}
	rand.Seed(time.Now().UnixNano())
	course.CourseId=strconv.Itoa(rand.Intn(1000))
	//add the course to the slice
	courses=append(courses,course)
	json.NewEncoder(w).Encode(courses)
}


func updateOneCourse(w http.ResponseWriter, r *http.Request){
	fmt.Println("Update One course")
	w.Header().Set("content-type","application/json")
	//grab id from request
	params:=mux.Vars(r)
	id:=params["id"]
	//loop over the course and find the course that matches the id from the request
	for i,course:=range courses{
		if course.CourseId==id{
			courses=append(courses[:i],courses[i+1:]...)
			var updatedCourse Course
		   _=json.NewDecoder(r.Body).Decode(&updatedCourse)
			updatedCourse.CourseId=id
			courses=append(courses,updatedCourse)
			json.NewEncoder(w).Encode(updatedCourse)
			return
		}
	}
	json.NewEncoder(w).Encode("course not found")
}