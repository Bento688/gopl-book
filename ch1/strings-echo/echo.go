package main

import (
	"fmt"
	"os"
)

func main() {
	// fmt.Println(strings.Join(os.Args[1:], " "))
	// fmt.Println(os.Args[1:])

	for i, arg := range os.Args {
		fmt.Printf("Index: %d\nArg: %s\n\n", i, arg)
	}
}
