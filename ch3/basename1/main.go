// clone of the 'basename' unix utility. implemented without libraries
package main

import "fmt"

func main() {
	s := "this/a/file/path.go"
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == '/' {
			// if found '/', take the string after it
			s = s[i+1:]
			break
		}
	}

	// preserve everything before the last '.'
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == '.' {
			s = s[:i]
			break
		}
	}
	fmt.Println(s)
}

