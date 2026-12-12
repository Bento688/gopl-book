// non-recursive version of comma
package main

import (
	"fmt"
)

func main() {
	number := "12345"
	fmt.Println(number)
	fmt.Printf("Result: %s\n", nonRecursiveComma(number))
}

// number === non-negative integer represented as string
func nonRecursiveComma(number string) string {
	var result string

	for len(number) > 3 {
		split := len(number) - 3
		result = "," + number[split:] + result
		number = number[:split]
	}

	return number + result
}
