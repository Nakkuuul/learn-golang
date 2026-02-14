package main

import (
	"fmt"
)

func main() {
	//map[keyType]valueType

	ages := map[string]int{
		"nakul":   20,
		"pratap":  44,
		"shubham": 15,
	}

	fmt.Println(ages["shubham"])
	fmt.Println(len(ages))

	// make with map
	// make(map[key]value)

	var scores map[string]int // nil map

	fmt.Println(scores)
	fmt.Println(scores["a"])

	scores = make(map[string]int)
	scores["math"] = 90

	fmt.Println(scores)

	// delete a value from map

	usersAge := map[string]int{
		"nakul":   20,
		"shubham": 15,
	}

	delete(usersAge, "nakul")
	delete(usersAge, "abcabc") // not present in the map but still wont throw any error
}
