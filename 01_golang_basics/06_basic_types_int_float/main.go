package main

import (
	"fmt"
)

func main() {
	age := 20
	fatherAge := 44

	sonFather := age + fatherAge

	sonFather++
	sonFather++

	testing := sonFather / fatherAge

	fmt.Println(testing)

	fever := 120.73
	fmt.Println(fever)
}
