package main

import (
	"fmt"
	"strconv"
)

func main() {
	x := 123
	y := fmt.Sprintf("%d", x)
	fmt.Println(y, strconv.Itoa(x))

	fmt.Println(strconv.FormatInt(int64(x), 2))

	fmt.Printf("x=%b\n", x)

	a, _ := strconv.Atoi("123")
	fmt.Println(a)

	b, _ := strconv.ParseInt("123", 10, 64)
	fmt.Println(b)
}
