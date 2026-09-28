// Echo 2 illustrates looping through with the "range" keyword
package main

import (
	"fmt"
	"os"
)

func main() {

	var s, sep string
	for _, value := range os.Args[1:] {
		s += sep + value
		sep = " "
	}
	fmt.Println(s)
}
