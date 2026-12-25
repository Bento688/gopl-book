// this package removes group of whitespaces using (unicode.IsSpace)
// into a single whitespace from []byte of unicode elements
package main

import (
	"fmt"
	"unicode"
)

func main() {
	theSlice := []byte{'t', 'h', 'a', 'n', 'k', 's', '\n'}
	theSlice2 := []byte{'a', ' ', ' ', 'b'}
	fmt.Printf("Original slice: %q\n", theSlice)
	fmt.Printf("After process: %q\n", removeSpaceGroupings(theSlice))
	fmt.Printf("Original slice2: %q\n", theSlice2)
	fmt.Printf("After process: %q\n", removeSpaceGroupings(theSlice2))
}

func removeSpaceGroupings(utfSlice []byte) []byte {
	index, counter := 0, 0

	for index < len(utfSlice) {
		// not a space, increment
		if !unicode.IsSpace(rune(utfSlice[index])) {
			index++
			continue
		}
		
		// is a space, process until not space
		for index+counter < len(utfSlice) && unicode.IsSpace(rune(utfSlice[index+counter])) {
			fmt.Printf("index: %d\tcounter: %d\tutfSlice[i]: %q\tutfSlice[i+counter]: %q\n", index, counter, utfSlice[index], utfSlice[index+counter])
			counter++
		}

		// final space, change the slice
		// utfSlice = append(utfSlice[:index], ' ')
		utfSlice = append(utfSlice[:index+1], utfSlice[index+counter:]...)
		counter = 0
		index++
	}
	return utfSlice
}
