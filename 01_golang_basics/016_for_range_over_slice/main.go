package main

import (
	"fmt"
)

func main() {
	num := []int{10, 20, 30, 40, 50}

	// for range
	total := 0

	for i, v := range num {
		fmt.Println(i)
		total += v
	}
	fmt.Println(total)
}
