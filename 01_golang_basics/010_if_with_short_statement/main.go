package main

import (
	"fmt"
)

func main() {
	items := 3
	pricePerItem := 45

	if total := items * pricePerItem; total >= 100 {
		fmt.Println("Overpriced")
	} else {
		fmt.Println("Price sounds good!")
	}

}
