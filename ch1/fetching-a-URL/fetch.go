// Fetch prints the content found at a URL.
package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

func main() {
	for _, url := range os.Args[1:] {

		if !strings.HasPrefix(url, "https://") {
			fmt.Printf("Prefix not found in: %s! Appending prefix.\n\n", url)
			url = fmt.Sprintf("%s%s", "https://", url)
		}

		resp, err := http.Get(url)
		if err != nil {
			fmt.Fprintf(os.Stderr, "fetch: %v\n", err)
			os.Exit(1)
		}
		// b, err := io.ReadAll(resp.Body)
		// resp.Body.Close()
		// if err != nil {
		// 	fmt.Fprintf(os.Stderr, "fetch: reading %s: %v\n", url, err)
		// }
		// fmt.Printf("%s", b)
		bytes, err := io.Copy(os.Stdout, resp.Body)
		fmt.Printf("Number of Bytes copied: %d\n\n", bytes)
		fmt.Printf("%s\n", resp.Status)
	}
}
