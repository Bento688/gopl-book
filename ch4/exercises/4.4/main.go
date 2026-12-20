// Exercise 4.4: Write a version of rotate that operates in a single pass.
package main

import "fmt"

func main() {
	// rotating a slice
	// previously: use 3 passes of reverse
	//
	// reverse(numsTwo[:2])
	// reverse(numsTwo[2:])
	// reverse(numsTwo)
	numsTwo := []int{0, 1, 2, 3, 4, 5}
	fmt.Printf("numsTwo initial: %v\n", numsTwo)
	fmt.Printf("numsTwo after: %v\n\n", rotate(numsTwo, 2))
}

// single-pass solution
func rotate(slice []int, rotation int) []int {
	// get up until n
	headSlice := slice[:rotation]
	tailSlice := slice[rotation:]

	slice = tailSlice
	slice = append(slice, headSlice...)
	return slice
}

// // previous version of rotate
// func reverse(s []int) {
// 	// this is basically the two pointer method
// 	// but we use Go's tuple assignment here
// 	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
// 		s[i], s[j] = s[j], s[i]
// 	}
// }


