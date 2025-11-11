package parse

import "testing"

func TestParseValues(t *testing.T) {
	seps := []string{",", ";", "."}

	tcs := []struct {
		name string
		in   string
		want []int
	}{
		{"정상적으로 실행되는 경우", "123,22;45.6", []int{123, 22, 45, 6}},
		{"공백 혹은 연달아서 구분자가 나온 경우", " 1,, 2; ;3..4 ", []int{1, 2, 3, 4}},
		{"숫자 외 값이 있는 경우", "10,abc;20.xx30", []int{10, 20}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			got := ParseValues(tc.in, seps)
			equals(t, got, tc.want)
		})
	}
}

func equals(t *testing.T, got, want []int) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("길이 불일치: got=%d, want=%d\n 결과: %v\n 기대: %v", len(got), len(want), got, want)
	}

	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("[%d] 번째 값 불일치: got=%d, want=%d\n 결과: %v\n 기대: %v",
				i, got[i], want[i], got, want)
		}
	}
}
