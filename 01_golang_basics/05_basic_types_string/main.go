package main

import (
	"fmt"
	"strings"
)

func main() {
	firstName := "Nakul"
	lastName := "Thakur"
	fullName := firstName + " " + lastName

	fmt.Println(fullName)

	fmt.Println(strings.ToUpper(fullName))
	fmt.Println(strings.ToLower(fullName))
}
