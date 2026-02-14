package main

import (
	"fmt"
)

func main() {
	isLogged := true

	isEmployee := true
	isAdmin := false
	isSuperAdmin := false

	age := 15

	if isLogged && isSuperAdmin && age >= 18 {
		fmt.Println("All access enabled")
	} else if isLogged && isAdmin && age >= 18 {
		fmt.Println("All the access except income")
	} else if isLogged && isEmployee && age >= 18 {
		fmt.Println("Basic Employee Access")
	} else {
		fmt.Println("Access Denied")
	}

}
