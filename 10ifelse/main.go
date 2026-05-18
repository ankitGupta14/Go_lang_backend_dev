package main

import "fmt"

// if else statement
func main() {
	fmt.Println("this is if else statement")
	loginCount := 34
	var result string

	if loginCount < 10 {
		result = "Regular User"
	} else {
		result = "somethings else"
	}
	fmt.Println(result)
	fmt.Println("this is my user ", result)
}
