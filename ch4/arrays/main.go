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

	// arrays are initialized with the zero value of the elements
	var q [3]int = [3]int{1, 2, 3}
	var r [3]int = [3]int{1, 2}
	fmt.Println(q)
	fmt.Println(r[2])

	// using ellipsis to get the length from the number of initializer values
	j := [...]int{1, 2, 3, 4}
	fmt.Printf("Length of j: %d\n", len(j))
	fmt.Printf("Type of j: %T\n", j)
}
