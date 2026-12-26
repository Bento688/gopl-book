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

	// nil maps
	// var ages2 map[string]int // THIS IS INVALID
	ages2 := map[string]int{} // THIS IS VALID -> initialized to an empty map
	ages2["carol"] = 21       // panic: assignment to nil map
	// must allocate the map before we can store in it

	// distinguishing a non-existent element and an element that happens to have a zero value
	// _, ok := ages["bob"]
	// if !ok { /* "bob" is not a key in this map; age == 0. */
	// }

	// or, the other form
	if _, ok := ages["bob"]; !ok { /* bob is not a key in this map */
	}

	map1 := map[string]int{
		"ben":   22,
		"julio": 23,
	}

	map2 := map[string]int{
		"ben":   22,
		"julio": 23,
	}

	fmt.Printf("map1 == map2: %t\n", equal(map1, map2))
}

// maps cannot be directly compared with each other
// to compare the values of maps, we would need to make a loop ourself
func equal(map1, map2 map[string]int) bool {
	if len(map1) != len(map2) {
		return false
	}

	for k, map1v := range map1 {
		if map2v, ok := map2[k]; !ok || map2v != map1v {
			return false
		}
	}
	return true
}
