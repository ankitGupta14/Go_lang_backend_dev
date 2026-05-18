package main

import "fmt"

// struct in go lang
func main() {
	fmt.Println("this is mystruc")
	// no inhertaince in go lang
	Ankit := User{"Ankit", "ankit@go.dev", true, 24}
	fmt.Println("This is User deatail: ", Ankit)
	fmt.Printf("Ankit details are: %+v\n", Ankit)

}

type User struct {
	Name   string
	Email  string
	Status bool
	Age    int
}
