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
	"crypto/sha512"
)

var flag512 bool
var flag384 bool

func init() {
	flag.BoolVar(&flag512, "512", false, "Activate to use SHA512 hashes")
	flag.BoolVar(&flag384, "384", false, "Activate to use SHA384 hashes")
	flag.Parse()
}

var ops = map[string]func(string)string{
	"256": func(value string) string { 
		arr := sha256.Sum256([]byte(value))
		return string(arr[:]) 
	},
	"384": func(value string) string {
		arr := sha512.Sum384([]byte(value))
		return string(arr[:]) 
	},
	"512": func(value string) string {
		arr := sha512.Sum512([]byte(value))
		return string(arr[:]) 
	},
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	if flag512 && flag384 {
		fmt.Println("Only one flag is allowed! Either -512 or -384")
		os.Exit(1)
	}

	var mode string
	if flag512 {
		mode = "512"
	} else if flag384 {
		mode = "384"
	} else {
		mode = "256"
	}
	fmt.Printf("Mode: %s\n", mode)


	for true {
		if scanner.Scan() {
			line := scanner.Text()
			fmt.Println("You entered:", line)
			fmt.Printf("Hash of your value: %x\n", ops[mode](line))
		}

		if err := scanner.Err(); err != nil {
			fmt.Fprintln(os.Stderr, "Error reading input:", err)
		}
	}
}
