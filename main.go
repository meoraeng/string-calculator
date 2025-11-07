package main

import (
	"fmt"
)

func inputValue() {
	var value int

	fmt.Print("원하는 값 입력: ")
	fmt.Scan(&value)
	fmt.Print(value)
}

func main() {
	inputValue()
}
