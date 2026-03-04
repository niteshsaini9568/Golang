package main

import (
	"fmt"
)

func add(a int, b int) (result int, err error) {
	result = a + b
	return result, nil
}

func main() {
	fmt.Println("Enter the 2 numbers")

	var a int
	var b int

	fmt.Scanln(&a)
	fmt.Scanln(&b)

	ans, err := add(a, b)

	fmt.Println("Addition of two numbers is ", ans, err)

}
