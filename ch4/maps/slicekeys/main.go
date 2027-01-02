// how do we make slices into keys?
package main

import "fmt"

// problem: a key in a slice must be comparable, however, slices are not comparable

// the approach
//
// since slices are incomparable, then the approach is to make it "indirectly" comparable.
//
// make a helper function that converts a given slice (or any other "incomparable" data types)
// and then make them comparable

func main() {
	var m = make(map[string]int)

	Add([]string{"a", "a", "a"}, m)
	Add([]string{"b", "b", "b"}, m)
	Add([]string{"c", "c", "c"}, m)
	Add([]string{"c", "c", "c"}, m)

	fmt.Printf("%d\n", Count([]string{"a", "a", "a"}, m))
	fmt.Printf("%d\n", Count([]string{"b", "b", "b"}, m))
	fmt.Printf("%d\n", Count([]string{"c", "c", "c"}, m))
}

func helper(strSlice []string) string {
	strToReturn := fmt.Sprintf("%q", strSlice)
	return strToReturn
}

func Add(strSlice []string, theMap map[string]int) {
	theMap[helper(strSlice)]++
}

func Count(strSlice []string, theMap map[string]int) int {
	return theMap[helper(strSlice)]
}
