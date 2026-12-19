// demonstration of sha256 using byte slices
package main

import (
	"crypto/sha256"
	"fmt"
)

func main() {

	hash1 := sha256.Sum256([]byte("X"))
	hash2 := sha256.Sum256([]byte("x"))

	fmt.Printf("%x\n%x\n%t\n%T\n", hash1, hash2, hash1 == hash2, hash1)
}
