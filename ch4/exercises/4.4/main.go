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
	// fmt.Printf("numsTwo after: %v\n\n", rotate(numsTwo, 2))
	rotateInPlaceSinglePass(numsTwo, 2)
	fmt.Printf("numsTwo after: %v\n\n", numsTwo)
}

// single-pass solution
// caveat: not in-place
func rotate(slice []int, rotation int) []int {
	// get up until n
	headSlice := slice[:rotation]
	tailSlice := slice[rotation:]

	slice = tailSlice
	slice = append(slice, headSlice...)
	return slice
}

// not single pass fuck
func rotateInPlace(slice []int, rotation int) {
	for range rotation {
		// always the frontmost element
		for i := range len(slice) - 1 {
			// swap between the 2
			slice[i], slice[i+1] = slice[i+1], slice[i]
		}
	}
}

func rotateInPlaceSinglePass(slice []int, rotation int) {
	n := len(slice)
	if n == 0 {
		return
	}

	rotation = rotation % n
	moved := 0

	for start := 0; moved < n; start++ {
		current := start
		temp := slice[current]

		for {
			destination := (current - rotation + n) % n

			slice[destination], temp = temp, slice[destination]

			current = destination
			moved++

			if current == start {
				break
			}
		}
	}
}

// // previous version of rotate
// func reverse(s []int) {
// 	// this is basically the two pointer method
// 	// but we use Go's tuple assignment here
// 	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
// 		s[i], s[j] = s[j], s[i]
// 	}
// }
