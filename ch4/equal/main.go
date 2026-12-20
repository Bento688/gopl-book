// equal checks if 2 slices are the same
package main

import "fmt"

// unlike arrays, slices are not directly comparable ([]byte is the only exception) using bytes.Equal

func main() {

	firstSlice := []string{"a", "b"}
	secondSlice := []string{"a", "b"}
	thirdSlice := []string{"c", "b"}
	
	fmt.Printf("firstSlice: %v\n", firstSlice)
	fmt.Printf("secondSlice: %v\n", secondSlice)
	fmt.Printf("thirdSlice: %v\n\n", thirdSlice)

	fmt.Printf("firstSlice == secondSlice: %t\n", equal(firstSlice, secondSlice))
	fmt.Printf("firstSlice == thirdSlice: %v\n", equal(firstSlice, thirdSlice))
	fmt.Printf("secondSlice == thirdSlice: %v\n", equal(secondSlice, thirdSlice))
}

func equal(x, y []string) bool {
	if len(x) != len(y) {
		return false
	}

	for i := range x {
		if x[i] != y[i] {
			return false
		}
	}
	return true
}
