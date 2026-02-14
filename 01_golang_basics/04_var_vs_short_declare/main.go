package main

import (
	"fmt"
)

func main() {
	var city string
	city = "Mumbai"

	var name = "Nakul" // infered to string

	fmt.Println(name, city)

	// :=

	followers := 5000

	followers += 1000

	firstName, lastName := "Nakul", "Thakur"

	fmt.Println(firstName, lastName)

}
