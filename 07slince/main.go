package main

import "fmt"

// slices in go lang
func main() {

	fmt.Println("ankit ")

	var ankitList = []string{"ankit ", "abab", "dfgh", "gfgie"}
	fmt.Println("types of ankit %T\n", ankitList)
	ankitList = append(ankitList, "gupta", "kali")
	fmt.Println(ankitList)
}
