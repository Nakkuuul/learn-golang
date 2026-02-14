package main

import (
	"fmt"
)

func main() {
	for i := 1; i <= 5; i++ {
		fmt.Println(i)
	}

	// sum till n numbers
	sumTill := 10
	sum := 0

	for j := 1; j <= sumTill; j++ {
		// sum = sum + j

		sum += j
	}
	fmt.Println(sum)
}
