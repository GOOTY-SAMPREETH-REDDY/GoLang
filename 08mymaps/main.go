package main

import "fmt"
func  main() {
	languages:=make(map[string]string);
	languages["en"] = "English"
	languages["hi"] = "Hindi"
	languages["te"] = "Telugu"
	languages["ml"] = "Malayalam"
	fmt.Println(languages)
	delete(languages,"hi")//deleting a key value pair from map using delete function
	fmt.Println(languages)
	
}
