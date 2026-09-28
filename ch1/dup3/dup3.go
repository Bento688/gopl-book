// Dup 3 takes everything all at once and then process that big gulp.
// I think that this is not the best idea because if the file is too big, then we might have a problem.
package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {

	counts := make(map[string]int)

	files := os.Args[1:]

	for _, filename := range files {

		// read the content of each filename
		fileBytes, err := os.ReadFile(filename)

		if err != nil {
				fmt.Fprintf(os.Stderr, "dup3: %v\n", err)
				continue
		}

		content := string(fileBytes)
		// then separate the content
		subStrings := strings.Split(content, "\n")

		for _, sub := range subStrings {
			counts[sub]++
		}
	}

	for line, n := range counts {
		if n > 1 {
			fmt.Printf("%d\t%s\n", n, line)
		}
	}
}
