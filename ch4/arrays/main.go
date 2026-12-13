package main

import "fmt"

func main() {
	var a [3]int
	fmt.Println(a[0]) // first element of the array
	fmt.Println(a[len(a)-1]) // last element of the array
	// len returns the number of elements (not bytes) of the array.

	// print indices and elements
	for i, v := range a {
		fmt.Printf("%d\t%d\n", i, v)
	}

	// print elements only
	for _, v := range a {
		fmt.Printf("\t%d\n", v)
	}
}
