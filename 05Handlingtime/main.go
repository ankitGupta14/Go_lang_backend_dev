package main

import (
	"fmt"
	"time"
)

// handling time in go lang
func main() {
	fmt.Println("welcome to our new pacakage")
	presentTime := time.Now()
	fmt.Println(presentTime)
	fmt.Println(presentTime.Format("22-04-2026 Wednesday"))

	createdDate := time.Date(2020, time.April, 10, 23, 23, 0, 0, time.UTC) // time.Date(year, month, day, hour, min, sec, nanosec, location)
	fmt.Println(createdDate)
	fmt.Println(createdDate.Format("01-02-2026"))
}
