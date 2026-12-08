// comma inserts commas in the right place for a non-negative integer string
package main

import "fmt"

func main() {
	// get integer input
	num := "12345"

	result := comma(num)
	fmt.Println(result)
}

func comma(s string) string {
	digits := len(s)
	if digits <= 3 {
		return s
	}
	return comma(s[:digits-3]) + "," + s[digits-3:]

}
