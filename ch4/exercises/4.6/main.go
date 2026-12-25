// this package removes group of whitespaces using (unicode.IsSpace)
// into a single whitespace from []byte of unicode elements
package main

import (
	"fmt"
	"unicode"
	"unicode/utf8"
)

func main() {
	theSlice := []byte{'t', 'h', 'a', 'n', 'k', 's', '\n'}
	theSlice2 := []byte{'a', ' ', ' ', 'b'}
	fmt.Printf("Original slice: %q\n", theSlice)
	fmt.Printf("After process: %q\n", removeSpaceGroupings(theSlice))
	fmt.Printf("Original slice2: %q\n", theSlice2)
	fmt.Printf("After process: %q\n", removeSpaceGroupings(theSlice2))

	fmt.Printf("[]byte(\"你好\u3000\u3000世界\"): %q\n", removeSpaceGroupings([]byte("你好\u3000\u3000世界")))

	
	// []byte("   ")
	// []byte("")
}

func removeSpaceGroupings(utfSlice []byte) []byte {
	index, counter := 0, 0

	for index < len(utfSlice) {
		// not a space, increment

		// decode the rune
		rune, size := utf8.DecodeRune(utfSlice[index:])
		if !unicode.IsSpace(rune) {
			index += size
			continue
		}

		// is a space, process until not space
		for index+counter < len(utfSlice) && unicode.IsSpace(rune) {
			counter += size
			rune, size = utf8.DecodeRune(utfSlice[index+counter:])
		}

		// final space, change the slice
		// utfSlice = append(utfSlice[:index], ' ')
		utfSlice[index] = ' '
		utfSlice = append(utfSlice[:index+1], utfSlice[index+counter:]...)
		counter = 0
		index++
	}
	return utfSlice
}
