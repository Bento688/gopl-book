package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"

	"gopl/ch2/tempconv"
)

func main() {
	var numbers []int

	if len(os.Args[1:]) < 1 {
		scanner := bufio.NewScanner(os.Stdin)

		fmt.Print("How many numbers will you enter? ")

		if !scanner.Scan() {
			fmt.Println("Could not read the number of entries")
			return
		}

		loops, err := strconv.Atoi(scanner.Text())
		if err != nil {
			fmt.Printf("Invalid number of entries: %v\n", err)
		}

		for i := range loops {
			fmt.Printf("Insert number[%d]: ", i)

			if !scanner.Scan() {
				fmt.Println("Could not read the number of entries")
				return
			}

			number, err := strconv.Atoi(scanner.Text())
			if err != nil {
				fmt.Printf("Error in handling your input: %d (%v)", number, err)
				os.Exit(1)
			}

			numbers = append(numbers, number)
		}

	} else {
		for _, arg := range os.Args[1:] {
			number, err := strconv.Atoi(arg)
			if err != nil {
				fmt.Printf("Error in handling your input: %d (%v)", number, err)
				os.Exit(1)
			}
			numbers = append(numbers, number)
		}
	}

	for _, num := range numbers {
		t := float64(num)
		f := tempconv.Fahrenheit(t)
		c := tempconv.Celsius(t)
		fmt.Printf("%s = %s, %s = %s\n",
			f, tempconv.FToC(f), c, tempconv.CToF(c))
	}
}
