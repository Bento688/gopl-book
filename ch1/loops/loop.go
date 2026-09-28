package main

import (
	"fmt"
	"math/rand/v2"
)

func main() {

	// randomInt := rand.IntN(100)
	// for randomInt < 50 {
	// 	fmt.Printf("Not good enough %d\n", randomInt)
	// 	randomInt = rand.IntN(100)
	// }

	for {
		randomInt := rand.IntN(100)

		if randomInt < 90 {
			fmt.Printf("Try again! You got: %d\n%b\n", randomInt, randomInt)
		} else {
			fmt.Printf("Finally! You got %d\n", randomInt)
			break
		}
	}
}
