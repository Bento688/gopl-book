// Use popcount function

package main

import (
	"bufio"
	"fmt"
	"gopl/ch2/popcount/util"
	"os"
	"strconv"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Insert number: ")

	if !scanner.Scan() {
		fmt.Println("Error in reading value!")
	}

	num, err := strconv.Atoi(scanner.Text())
	if err != nil {
		fmt.Println("Error when converting value!")
	}

	fmt.Printf("Number of bits (Lookup) in %d is: %d\n", num, util.PopCount(int64(num)))
	fmt.Printf("Number of bits (Shift) in %d is: %d\n", num, util.PopCountShift(int64(num)))
	fmt.Printf("Number of bits (Shift value) in %d is: %d\n", num, util.PopCountShiftVal(int64(num)))
	fmt.Printf("Number of bits (Right Most) in %d is: %d\n", num, util.PopCountShiftRightMost(int64(num)))
}
