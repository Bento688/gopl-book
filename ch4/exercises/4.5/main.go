// Exercise 4.5: Write an in-place function to eliminate adjacent duplicates in a []string slice.
package main

import "fmt"

// "adjacent": element right next to it
// IF duplicate delete.
// 		THEN adjust the index --> involves shifting, O(n2)

func main() {

	strSlice := []string{"a", "a", "a", "b", "c", "c"}
	strSlice2 := []string{"a"}
	strSlice3 := []string{"a", "b", "c", "d", "d", "d"}
	strSlice4 := []string{"a", "b", "c"}
	fmt.Printf("before removing duplicates: %q\n", strSlice)
	fmt.Printf("before removing duplicates: %q\n", strSlice2)
	fmt.Printf("before removing duplicates: %q\n", strSlice3)
	fmt.Printf("before removing duplicates: %q\n\n", strSlice4)
	fmt.Printf("after removing duplicates: %q\n", removeDuplicate(strSlice))
	fmt.Printf("after removing duplicates: %q\n", removeDuplicate(strSlice2))
	fmt.Printf("after removing duplicates: %q\n", removeDuplicate(strSlice3))
	fmt.Printf("after removing duplicates: %q\n", removeDuplicate(strSlice4))
}

func removeDuplicate(strings []string) []string {
	// go from left to right
	i := 0
	running := true
	for running {
		// just keep the index in mind
		if i < len(strings)-1 {
			if strings[i] == strings[i+1] {
				// remove
				strings = append(strings[:i+1], strings[i+2:]...)
			} else {
				i++
			}
		} else {
			running = false
			return strings
		}

		// if duplicate, then index stay, if not, remove, then index should move

		// // IF duplicate then remove
		// // check bounds
		// if (i-counter)+1 < len(strings) {
		// 	// print index, index + 1, current index value, index + 1 value
		// 	fmt.Printf("index: %d\tindex+1: %d\tstrings[i]: %q\tstrings[i+1]: %q\n", i, i+1, strings[i-counter], strings[i+1])
		// 	if strings[i-counter] == strings[(i-counter)+1] {
		// 		strings = append(strings[:(i-counter)+1], strings[(i-counter)+2:]...)
		// 		// need to somehow reset the i to 0 again...
		// 		counter = 1
		// 	}
		// }
		// // IF no, then nothing(?)
	}
	return strings
}
