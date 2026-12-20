// Exercise 4.3: Rewrite reverse to use an array pointer instead of a slice.
package main

import "fmt"

// original reverse
func reverse(s []int) {
	// this is basically the two pointer method
	// but we use Go's tuple assignment here
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}

func reversePointer(arr *[5]int) {
	for i, j := 0, len(*arr)-1; i < j; i, j = i+1, j-1  {
		// *(arr) + i, *arr[j] = *arr[j], *arr[i]
		// *arr[i]
		arr[i], arr[j] = arr[j], arr[i]
	}
}
// confirmed that there is no way to take an array of any length
// this is already the correct implementation

// re-write
func main() {
	arr := [5]int{1, 2, 3, 4, 5}
	reversePointer(&arr)
	fmt.Printf("%v\n", arr)
}
