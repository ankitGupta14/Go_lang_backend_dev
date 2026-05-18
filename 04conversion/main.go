package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// conversion in go lang
func main() {
	fmt.Println("welcome to our home delevery app")
	fmt.Println("Pls rate our experince between 1 to 5")

	reader := bufio.NewReader(os.Stdin)
	rating, _ := reader.ReadString('\n')

	fmt.Println("Thanks for share our experince:", rating)

	numRating, err := strconv.ParseFloat(strings.TrimSpace(rating), 64) //

	if err != nil {
		fmt.Println(err)

	} else {
		fmt.Println("Added 1 to your our experince: ", numRating+1) // numRating+1 is for add 1 to our experince
	}
}
