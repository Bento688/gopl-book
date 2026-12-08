// simpler implementation of the 'basename' unix utility.
package main

import (
	"fmt"
	"strings"
)

func main() {
	s := "this/is/a/file/path.go"

	// slug := s[strings.LastIndex(s, "/")+1:]
	// removed := slug[:strings.LastIndex(slug, ".")]

	// let's make the readability as absurd as possible
	// processed := s[strings.LastIndex(s, "/")+1 : strings.LastIndex(s, ".")]

	// the version from the book
	processed := basename(s)

	fmt.Println(processed)
}

// the version from the book
func basename(s string) string {
	slash := strings.LastIndex(s, "/") // -1 if "/" not found
	s = s[slash+1:]
	if dot := strings.LastIndex(s, "."); dot >= 0 {
		s = s[:dot]
	}
	return s
}
