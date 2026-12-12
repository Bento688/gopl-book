// checks whether 2 strings are anagrams
// anagrams e.g.:
// post <-> stop
// eart <-> heart
package main

import "fmt"

func main() {
	string1 := "earth"
	string2 := "heart"
	fmt.Printf("String 1: %s\nString 2: %s\nIs Anagram? %t\n", string1, string2, isAnagram(string1, string2))
}

func isAnagram(string1 string, string2 string) bool {
	// how the fuck do we solve this using buffers?
	//
	// what if we use the byte values? (the sum of all of the runes)

	var string1SumOfRunes int
	var string2SumOfRunes int

	// for each one of them, get the sum, and then compare
	for _, r := range string1 {
		string1SumOfRunes += int(r)
	}

	for _, r := range string2 {
		string2SumOfRunes += int(r)
	}

	if string1SumOfRunes != string2SumOfRunes {
		return false
	}
	return true
}
