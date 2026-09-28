// This program fetches URLs concurrently using Goroutines and channels.
package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

func main() {
	start := time.Now()
	ch := make(chan string)

	fileName := os.Args[1]

	if fileExists(fileName) {
		fmt.Printf("File: %s already exists!. Aborting.", fileName)
		os.Exit(1)
	}

	file, err := os.Create(fileName)
	if err != nil {
		fmt.Printf("Error when creating file: %s Aborting.", fileName)
		os.Exit(1)
	}
	defer file.Close()

	for _, url := range os.Args[2:] {
		go fetch(url, ch, file) // start a goroutine
	}

	for range os.Args[2:] {
		fmt.Println(<-ch) // receive string from channel ch
	}

	fmt.Printf("%.2fs elpased\n", time.Since(start).Seconds())
}

func fetch(url string, ch chan<- string, file *os.File) {

	start := time.Now()

	resp, err := http.Get(url)
	if err != nil {
		ch <- fmt.Sprint(err)
		return
	}

	nbytes, err := io.Copy(file, resp.Body)
	if err != nil {
		ch <- fmt.Sprintf("While reading %s: %v", url, err)
	}

	secs := time.Since(start).Seconds()

	ch <- fmt.Sprintf("%.2fs %7d %s", secs, nbytes, url)
}

func fileExists(filename string) bool {
	_, err := os.Stat(filename)
	if err == nil {
		return true // File exists
	}
	if errors.Is(err, os.ErrNotExist) {
		return false // File explicitly does not exist
	}
	// Schrodinger's file: another error occurred (e.g., permission denied).
	// The file likely exists, but we cannot read its stats.
	return true
}
