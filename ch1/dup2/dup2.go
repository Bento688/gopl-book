// Dup2 can use stdio or a list of files
package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	counts := make(map[string]int)
	files := os.Args[1:]

	if len(files) == 0 {
		countLines(os.Stdin, counts)

		for line, n := range counts {
			if n > 1 {
				fmt.Printf("%d\t%s\n", n, line)
			}
		}

	} else {
		// loop through files
		for _, filename := range files {
			file, err := os.Open(filename)

			if err != nil {
				fmt.Fprintf(os.Stderr, "dup2: %v\n", err)
				continue
			}

			// check if file has duplicate
			// countLines(file, counts)
			hasDuplicate := fileHasDuplicate(file)

			if hasDuplicate {
				counts[filename]++
			}
			// then close
			file.Close()
		}

		for filename, _ := range counts {
			fmt.Printf("%s\n", filename)
		}
	}
}

func countLines(f *os.File, counts map[string]int) {

	input := bufio.NewScanner(f)
	for input.Scan() {

		if input.Err() != nil {
			fmt.Fprintf(os.Stderr, "dup2: %v\n", input.Err())
		}

		counts[input.Text()]++
	}
}

func fileHasDuplicate(f *os.File) bool {
	countMap := make(map[string]int)

	input := bufio.NewScanner(f)
	for input.Scan() {

		if input.Err() != nil {
			fmt.Fprintf(os.Stderr, "dup2: %v\n", input.Err())
		}

		countMap[input.Text()]++
	}

	if len(countMap) != 0 {
		return true
	}
	return false

}
