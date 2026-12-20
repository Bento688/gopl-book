package main

import "fmt"

func main() {
	slice := []int{1, 2, 3, 4}
	fmt.Printf("Length: %d\tCap: %d\n", len(slice), cap(slice))
	slice = remove(slice, 2)
	fmt.Printf("Slice: %v\n", slice)
	fmt.Printf("(After) Length: %d\tCap: %d\n", len(slice), cap(slice))
}

// finding: the capacity is preserved. but they just have different lengths now (because they still share the same underlying array)

func remove(slice []int, i int) []int {
	copy(slice[i:], slice[i+1:])
	return slice[:len(slice)-1]
}
