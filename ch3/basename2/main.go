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

	processed := s[strings.LastIndex(s, "/") + 1 : strings.LastIndex(s, ".")]

	// let's make the readability as absurd as possible

	fmt.Println(processed)
}
