package parse

import (
	"strconv"
	"strings"
)

func findNextSeparator(value string, separators []string) (idx int, sep string) {
	minIndex := -1
	for _, s := range separators {
		i := strings.Index(value, s)
		if shouldSkip(i, minIndex) {
			continue
		}

		minIndex = i
		sep = s
	}
	return minIndex, sep
}

func shouldSkip(i, minIndex int) bool {
	// 구분자를 못찾거나, 앞쪽에 다른 구분자가 있으면 스킵
	return i == -1 || (minIndex != -1 && i >= minIndex)
}

func appendInt(out *[]int, s string) {
	s = strings.TrimSpace(s)
	if s == "" {
		return
	}
	if n, err := strconv.Atoi(s); err == nil {
		*out = append(*out, n)
	}
}

// 구분자를 기준으로 문자열을 잘라 []int로 반환
func ParseValues(value string, separators []string) []int {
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
