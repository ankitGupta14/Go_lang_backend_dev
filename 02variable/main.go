package main

import "fmt"

// variable in go lang
const baba string = "jai shree ram jai hanuman"

func main() {
	var name string = "Ankit gupta"
	fmt.Println(name)
	fmt.Printf("variable is of type: %T \n", name) // %T is for type of the variable

	var isVerfiyed bool = true
	fmt.Println(isVerfiyed)
	fmt.Printf("variable is of type: %T \n", isVerfiyed) // %T is for type of the variable

	var age int = 35
	fmt.Println(age)
	fmt.Printf("variable is of type: %T \n", age) // %T is for type of the variable

	var smallValue uint8 = 255
	fmt.Println(smallValue)
	fmt.Printf("variable is of type: %T \n", smallValue) // %T is for type of the variable

	var num float32 = 234.752459648
	fmt.Println(num)
	fmt.Printf("variable is of type: %T \n", num) // %T is for type of the variable

	// default values and some aliases
	var defaultInt int
	var defaultString string
	var defaultBool bool
	fmt.Printf("%v %v %v \n", defaultInt, defaultString, defaultBool) // %v is for default value of the variable

	// implicit type
	var website = "ankit.com"
	fmt.Println(website)

	// no var style
	numberOfAnkit := 528524.0
	fmt.Println(numberOfAnkit)

	fmt.Println(baba)
	fmt.Printf("variable is of type: %T \n", baba)
}
