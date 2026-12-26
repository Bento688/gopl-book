// demonstration of the make function to create maps
package main

import (
	"fmt"
	"sort"
)

func main() {

	// ages := make(map[string]int) // mappings from string to int

	ages := map[string]int{
		"alice": 31,
		"alex":  29,
	}

	// ages["alex"] = 41

	fmt.Println(ages["alice"])
	fmt.Println(ages["alex"])

	// otherMap := map[string]int{} // this is another way to make an empty map

	// delete(ages, "alex")
	// fmt.Println(ages["alex"]) // prints 0 (huh? weird...)
	// EXPLANATION: a map lookup using a key that isn't present returns the zero value of the type

	ages["bob"]++

	// in practice, the order of the keys will be random
	for name, age := range ages {
		fmt.Printf("Name: %s\tAge:%d\n", name, age)
	}
	fmt.Print("\n")

	// print values in a map in an alphabetical order
	// var names []string
	names := make([]string, 0, len(ages))
	// only need keys, so omit the second loop variable
	for name := range ages {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		fmt.Printf("Name: %s\tAge:%d\n", name, ages[name])
	}
}
