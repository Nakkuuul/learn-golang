package main

import (
	"fmt"
)

func main() {
	score := 91

	if score >= 90 {
		fmt.Println("A Grade")
	} else if score >= 75 {
		fmt.Println("B Grade")
	} else if score >= 45 {
		fmt.Println("C Grade")
	} else {
		fmt.Println("D Grade")
	}
}
