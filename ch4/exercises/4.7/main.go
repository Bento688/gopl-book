// reverse, but for utf-8 encoded string
package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	s := []byte("hello, 世界")
	s2 := []byte("hello, 世界")

	fmt.Println(string(s))
	fmt.Println(string(s2))

	reverseUtf8(s)
	reverseLinear(s2)

	fmt.Println(string(s))
	fmt.Println(string(s2))
}

func reverseUtf8(s []byte) {
	left, right := 0, len(s)
	var tempLeft, tempRight [utf8.UTFMax]byte

	for left < right {
		_, leftSize := utf8.DecodeRune(s[left:right])
		_, rightSize := utf8.DecodeLastRune(s[left:right])

		// if only single rune left, return
		if leftSize+rightSize > right-left {
			break
		}

		// 3 slices
		// L := str[left:left+leftSize]
		// M := str[left+leftSize:right-rightSize]
		// R := str[right-rightSize:right]

		copy(tempLeft[:], s[left:left+leftSize])
		copy(tempRight[:], s[right-rightSize:right])

		copy(s[left+rightSize:], s[left+leftSize:right-rightSize])

		copy(s[left:], tempRight[:rightSize])
		copy(s[right-leftSize:right], tempLeft[:leftSize])

		left += rightSize
		right -= leftSize
	}
}

func reverseLinear(s []byte) {
	for i := 0; i < len(s); {
		_, size := utf8.DecodeRune(s[i:])

		reverse(s[i : i+size])

		i += size
	}

	reverse(s)
}

// original reverse
func reverse(s []byte) {
	// this is basically the two pointer method
	// but we use Go's tuple assignment here
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}
