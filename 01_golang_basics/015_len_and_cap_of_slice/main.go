package main

import "fmt"

func main() {
	// length is how many elements currently we have
	// capacity is how many elements are there that we can store
	// make([]dataType, length, capacity)

	test := make([]int, 0, 5)

	fmt.Println(test, len(test), cap(test))

	test = append(test, 10)
	test = append(test, 15)
	test = append(test, 20, 25)

	fmt.Println(test, len(test), cap(test))

	// if in case we are exceeding the capacity of a slice then go grows the backing array
	// in small slice the capacity will double
	// in large slice the growth rate is reduced and increased by the factor of 1.25x plus some extra bytes

	//...
	// spreads: to append two different slices

	firstName := []string{"Nakul"}
	lastName := []string{"Thakur"}

	firstName = append(firstName, lastName...)

	fmt.Println(firstName)

}
