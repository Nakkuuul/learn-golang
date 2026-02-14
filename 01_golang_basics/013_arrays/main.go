package main

import (
	"fmt"
)

func main() {
	// fixed size and cannot grow
	var students [5]string

	students[0] = "Nakul"
	students[1] = "Thakur"
	students[2] = "Samarpit"
	students[3] = "Maurya"
	students[4] = "Suraj"

	fmt.Println(students)

	// array literal
	size := [5]int{1, 2, 3, 4, 5}

	fmt.Println(len(size))
}
