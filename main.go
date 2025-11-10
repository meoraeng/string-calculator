package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	CUSTOM_PREFIX = "//"
	CUSTOM_SUFFIX = `\n`
)

func input() string {
	reader := bufio.NewReader(os.Stdin)
	text, _ := reader.ReadString('\n') // 줄바꿈 전까지 읽기
	return strings.TrimRight(text, "\r\n")
}

func searchCustomSeparator(value string) (custom string, rest string, err error) {
	prefixIdx := strings.Index(value, CUSTOM_PREFIX)
	if prefixIdx == -1 {
		return "", "", fmt.Errorf("missing // prefix")
	}
	body := value[prefixIdx+len(CUSTOM_PREFIX):] // '//' 건너뛰기

	suffixIdx := strings.Index(body, CUSTOM_SUFFIX)
	if suffixIdx == -1 {
		return "", "", fmt.Errorf(`missing literal \n after custom separator`)
	}

	custom = body[:suffixIdx] // // \n 사이
	rest = body[suffixIdx+len(CUSTOM_PREFIX):]
	return custom, rest, nil
}

func findNextSeparator(value string, separators []string) (idx int, sep string) {
	minIndex := -1

	for _, s := range separators {
		i := strings.Index(value, s)
		if validateIdx(i, minIndex) {
			continue
		}
		minIndex = i
		sep = s
	}
	return minIndex, sep
}

func validateIdx(i, minIndex int) bool {
	// 못 찾았거나 더 앞쪽에 구분자가 있으면 스킵
	return i == -1 || (minIndex != -1 && i >= minIndex)
}

func parseValues(value string, separators []string) []int {
	var result []int

	for {
		idx, sep := findNextSeparator(value, separators)

		if idx == -1 {
			appendInt(&result, value)
			return result
		}

		appendInt(&result, value[:idx])
		value = value[idx+len(sep):]
	}
}

func appendInt(result *[]int, s string) {
	s = strings.TrimSpace(s)
	if s == "" { // 비어있는 경우 스킵
		return
	}
	if n, err := strconv.Atoi(s); err == nil { // 값이 있다면 파싱해서 배열 갱신
		*result = append(*result, n)
	}
}

func main() {
	fmt.Print("원하는 값 입력: ")
	inputValue := input()

	custom, valuePart, err := searchCustomSeparator(inputValue)
	if err != nil {
		fmt.Println("parse error:", err)
		return
	}
	separators := []string{",", ";", custom}

	result := parseValues(valuePart, separators)

	sum := 0

	for _, number := range result {
		sum += number
	}

	fmt.Println(sum)
}
