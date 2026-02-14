package main

import "fmt"

func main() {
	// slices are most common collection type
	// it can be dymanic unlike arrays and it can grow
	// []type{...}

	name := []string{"Nakul", "Pratap", "Thakur"}

	fmt.Println(name)
	fmt.Println(len(name))
	fmt.Println(name[len(name)-1])

	// empty slice literal
	var nums []int
	nums = append(nums, 10)
	nums = append(nums, 15)
	nums = append(nums, 20)
	nums = append(nums, 25)

	fmt.Println(nums)
}
