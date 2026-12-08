// intsToString is like fmt.Sprintf(values) but add commas.
package main

import (
	"bytes"
	"fmt"
)

func main () {
	nums := []int{1, 2, 3}
	fmt.Println(intsToString(nums))
}

func intsToString(values []int) string {
	var buf bytes.Buffer
	buf.WriteByte('[')
	for i, v := range values {
		if i > 0 {
			buf.WriteString(", ")
		}
		fmt.Fprintf(&buf, "%d", v)
	}
	buf.WriteByte(']')
	return buf.String()
}
