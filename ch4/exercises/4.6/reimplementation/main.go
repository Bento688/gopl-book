// re-implementation from the top of my head
// since it came into my mind when I am showering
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
	fmt.Printf("After process: %q\n", removeSpace(theSlice))
	fmt.Printf("Original slice2: %q\n", theSlice2)
	fmt.Printf("After process: %q\n", removeSpace(theSlice2))

	fmt.Printf("[]byte(\"你好\u3000\u3000世界\"): %q\n", removeSpace([]byte("你好\u3000\u3000世界")))
	fmt.Printf("(linear) []byte(\"你好\u3000\u3000世界\"): %q\n", removeSpace([]byte("你好\u3000\u3000世界")))
	fmt.Printf("[]byte(\"  \"): %q\n", removeSpace([]byte("   ")))

}

func removeSpace(theString []byte) []byte {
	read, write := 0, 0
	head := false

	for read < len(theString) {
		// if not space?
		rune, size := utf8.DecodeRuneInString(string(theString[read:]))
		if !unicode.IsSpace(rune) {
			// copy, then increment with the size of the rune
			copy(theString[write:write+size], theString[read:read+size])
			read += size
			write += size
			continue
		}

		// replace with a single ASCII space
		// if the first one (beginning of head == size is 0)
		if head == false {
			head = true
			read += size
			theString[write] = ' '
			write++
			continue
		}

		// not the beginning of th head
		read += size
	}
	return theString[:write]
}
