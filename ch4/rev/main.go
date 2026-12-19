// rev reverses a slice in place
package main

import "fmt"

func main() {
	nums := []int{1, 2, 3, 4, 5}
	fmt.Printf("Slice: %v\n", nums)
	reverse(nums)
	fmt.Printf("Slice after: %v\n", nums)
}

func reverse(s []int) {
	// this is basically the two pointer method
	// but we use Go's tuple assignment here
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}
