package main

import (
	"bufio"
	"fmt"
	"os"
)

// user input in go lang
func main() {
	welcome := "Welcome to user input golang!"
	fmt.Println(welcome)

	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Enter the Feedback for our services:")

	// comma ok syntax ||err ok syntax
	// i want ever i want like input, _ :=
	feedback, _ := reader.ReadString('\n')
	fmt.Println("Thanks for Feedback:", feedback)
	fmt.Printf("type of the rating input: %T", feedback)

}
