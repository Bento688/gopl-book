// demo of the built-in new function in go

package main

import "fmt"

func main() {
	p := new(int)
	q := new(int)

	// prints the pointer immediately.
	fmt.Println(p)
	// print the value addressed by the pointer.
	fmt.Println(*p)
	
	*p = 2
	fmt.Println(*p)

	fmt.Println(p == q)

}

func delta(old, new int) int {
	return new - old
}
