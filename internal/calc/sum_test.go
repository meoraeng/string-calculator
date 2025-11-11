package calc

import "testing"

func TestSumInts(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		sum  int
	}{
		{"빈 값인 경우", nil, 0},
		{"값이 하나인 경우", []int{42}, 42},
		{"값이 여럿인 경우", []int{1, 2, 3, 4}, 10},
		{"음수가 있는 경우", []int{-3, 5, -2}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SumInts(tt.in); got != tt.sum {
				t.Fatalf("합계(%v)=%d, 예상값 %d", tt.in, got, tt.sum)
			}
		})
	}
}
