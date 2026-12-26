// dedup does not print strings that are already seen before
package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	seen := map[string]bool{}
	input := bufio.NewScanner(os.Stdin)
	for input.Scan() {
		line := input.Text()
		if !seen[line] {
			seen[line] = true
			fmt.Printf("New line!: %s\n", line)
		}
	}

	if err := input.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "dedup: %v\n", err)
		os.Exit(1)
	}
}
