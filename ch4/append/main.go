// hypothetical under the hood of the append() built-in function for slices
package main

import "fmt"

func main() {
	intSlice := []int{1, 2}
	fmt.Printf("Slice: %v\n", intSlice)
	intSlice = appendInt(intSlice, 3)
	fmt.Printf("Slice after: %v\n", intSlice)
}

// x = the current slice
// y = the element to be added to the slice
// z = the new slice to return
func appendInt(x []int, y int) []int {
	var z []int
	zlen := len(x) + 1
	// check the capacity
	if zlen < cap(x) {
		// if len is still smaller than available capacity, then x capacity should be zlen
		z = x[:zlen]
	} else {
		// grow the array and then copy. grow by doubling
		zcap := zlen	
		if zcap < 2 * len(x) {
			// double the size of the array
			zcap = 2 * len(x)
		}
		z = make([]int, zlen, zcap)
		copy(z, x)
	}
	z[len(x)] = y
	return z
}
