package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/meoraeng/string-calculator/internal/calc"
	"github.com/meoraeng/string-calculator/internal/parse"
)

func input() string {
	reader := bufio.NewReader(os.Stdin)
	text, _ := reader.ReadString('\n')     // 줄바꿈 전까지 읽기
	return strings.TrimRight(text, "\r\n") // 콘솔 CR/LF 제거
}

func main() {
	fmt.Print("원하는 값 입력: ")
	inputValue := input()

	custom, valuePart, err := parse.SearchCustomSeparator(inputValue)
	if err != nil {
		fmt.Println("파싱에 실패했습니다: ", err)
		return
	}

	separators := []string{",", ";"}
	if custom != "" { //
		separators = append(separators, custom)
	}
	values := parse.ParseValues(valuePart, separators)
	fmt.Println(calc.SumInts(values))

}
