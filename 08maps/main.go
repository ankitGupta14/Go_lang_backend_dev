package main

import "fmt"

// maps in go lang
func main() {
	fmt.Println("This is maps function")

	languages := make(map[string]string)

	languages["Go"] = "Golang"
	languages["Js"] = "JavaScript"
	languages["Css"] = "Css Styling"
	languages["Ruby"] = "Ruby lan"
	languages["HTML"] = "Hyper text markup language"

	fmt.Println("This is list of languages: ", languages)
	fmt.Println("short of go:", languages["Go"])

	delete(languages, "Css")
	fmt.Println("List of update languages: ", languages)

	//loops areinteresting in golang

	for key, value := range languages {
		fmt.Printf("For key %v, value is %v\n", key, value)
	}

}
