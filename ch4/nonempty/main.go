package main

import "fmt"

func main() {
	strSlice := []string{"Apple", "", "Cherry", "", "", "Banana"}
	fmt.Printf("Nonempty: %v\n", nonempty(strSlice))
}

func nonempty(strings []string) []string {
	i := 0
	for _, s := range strings {
		// initial value of the strings slice
		fmt.Printf("Initial strings: %v\n", strings)
		if s != "" {
			strings[i] = s
			i++
		}
		fmt.Printf("i: %d\n", i)
		// after the edit
		fmt.Printf("After the edit: %v\n\n", strings)
	}
	return strings[:i]
}
