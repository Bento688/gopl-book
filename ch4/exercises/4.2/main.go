// Exercise 4.2: Write a program that prints the
// SHA256 hash of its standard input by default but
// supports a command-line flag to print the
// SHA384 or SHA512 hash instead.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"crypto/sha256"
)

var flag512 bool
var flag384 bool

func init() {
	flag.BoolVar(&flag512, "512", false, "Activate to use SHA512 hashes")
	flag.BoolVar(&flag384, "384", false, "Activate to use SHA384 hashes")
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for true {
		if scanner.Scan() {
			line := scanner.Text()
			fmt.Println("You entered:", line)
			fmt.Printf("Hash of your value: %x\n", sha256.Sum256([]byte(line)))
		}

		if err := scanner.Err(); err != nil {
			fmt.Fprintln(os.Stderr, "Error reading input:", err)
		}
	}
}
