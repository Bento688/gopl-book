// rev reverses a slice in place
package main

import "fmt"

func main() {
	nums := []int{1, 2, 3, 4, 5}
	fmt.Printf("Slice: %v\n", nums)
	reverse(nums)
	fmt.Printf("Slice after: %v\n\n", nums)

	// rotating a slice
	numsTwo := []int{0, 1, 2, 3, 4, 5}
	fmt.Printf("numsTwo initial: %v\n", numsTwo)
	reverse(numsTwo[:2])
	reverse(numsTwo[2:])
	reverse(numsTwo)
	fmt.Printf("numsTwo after: %v\n\n", numsTwo)

	// flipped, does it produce the same result?
	numsThree := []int{0, 1, 2, 3, 4, 5}
	fmt.Printf("numsThree initial: %v\n", numsThree)
	reverse(numsThree[2:])
	reverse(numsThree[:2])
	reverse(numsThree)
	fmt.Printf("numsThree after: %v\n\n", numsThree)

	// yeah they do produce the same results
}

func reverse(s []int) {
	// this is basically the two pointer method
	// but we use Go's tuple assignment here
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}
