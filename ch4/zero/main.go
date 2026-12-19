// zeroes an array
package main

import "fmt"

func main() {
	exampleArray := [32]byte{31: 100}
	fmt.Printf("The value in the 31th index: %d\n", exampleArray[31])
	zero(&exampleArray)
	fmt.Printf("The value in the 31th index after zeroed: %d\n", exampleArray[31])
}

func zero(ptr *[32]byte) {
	*ptr = [32]byte{}
}
