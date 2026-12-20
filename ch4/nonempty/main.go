package main

import "fmt"

func main() {
	strSlice := []string{"Apple", "", "Cherry", "", "", "Banana"}
	fmt.Printf("Nonempty: %q\n", nonempty2(strSlice))
	fmt.Printf("Leftover values: %q\n", strSlice)
	// this shows that the underlying array is changed
}

func nonempty(strings []string) []string {
	i := 0
	for _, s := range strings {
		// initial value of the strings slice
		fmt.Printf("Initial strings: %q\n", strings)
		if s != "" {
			strings[i] = s
			i++
		}
		fmt.Printf("i: %d\n", i)
		// after the edit
		fmt.Printf("After the edit: %q\n\n", strings)
	}
	return strings[:i]
}

func nonempty2(strings []string ) []string {
	out := strings[:0]
	for _, s := range strings {
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}
