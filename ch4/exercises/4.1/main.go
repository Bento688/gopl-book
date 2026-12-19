// Exercise 4.1: Write a function that counts the number of bits
// that are different in two SHA256
// hashes. (See PopCount from Section 2.6.2.)
package main

import (
	"crypto/sha256"
	"fmt"
	"math"
)

func main() {
	hash1 := sha256.Sum256([]byte("X"))
	hash2 := sha256.Sum256([]byte("x"))

	count1 := PopCountShiftRightMost(hash1)
	count2 := PopCountShiftRightMost(hash2)

	// print the difference
	fmt.Printf(
		"Value of hash1: %x\nValue of hash2: %x\nNumber of set bits in hash1: %d\nNumber of set bits in hash2: %d\nAbsolute difference between their bits: %d\n",
		hash1,
		hash2,
		count1,
		count2,
		int(math.Abs(float64(count1-count2))),
	)
}

func PopCountShiftRightMost(x [32]byte) int {
	var bits int
	for i := range x {
		for x[i] != 0 {
			x[i] = x[i] & (x[i] - 1)
			bits++
		}
	}
	return bits
}
