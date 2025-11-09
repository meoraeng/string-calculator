package main

import (
	"fmt"
	"strings"
)

const (
	CUSTOM_PREFIX = "//"
	CUSTOM_SUFFIX = "\\n"
)

type Separator struct {
	basicSeparator  string
	customSeparator string
}

func input() string {
	var value string
	fmt.Print("원하는 값 입력: ")
	fmt.Scan(&value)
	return value
}

func searchCustomSeparator(value string) string {
	prefixIdx := strings.Index(value, CUSTOM_PREFIX) + len(CUSTOM_PREFIX)
	suffixIdx := strings.Index(value, CUSTOM_SUFFIX)
	return value[prefixIdx:suffixIdx]
}

func setCustomSeparator(s *Separator, inputValue string) {
	s.customSeparator = searchCustomSeparator(inputValue)
}

func searchSeparators() {

}

func splitInputValue() {

}

func parseSplitedInput() {

}

func main() {
	inputValue := input()

	sep := Separator{}
	setCustomSeparator(&sep, inputValue)
	fmt.Print(sep)
}
