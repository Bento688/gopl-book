// Experimenting with strings in go

package main

import "fmt"

func main() {
	s := "hello, world!"
	fmt.Println(len(s)) // number of bytes in a string
	fmt.Println(s[0], s[7])

	// panic (acessing something outside the index)
	c := s[len(s)]
	fmt.Println(c)
}
