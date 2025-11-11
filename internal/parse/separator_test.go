package parse

import "testing"

func TestSearchCustomSeparator(t *testing.T) {
	tcs := []struct { // Source 문법과 같이 동시에 여러 테스트 케이스 실행
		name   string
		in     string
		custom string
		rest   string
	}{
		{
			name:   "커스텀이 있고 정상 작동하는 경우", // 테스트 이름 명시
			in:     "//.\\n123,22;45.6",
			custom: ".",
			rest:   "123,22;45.6",
		},
		{
			name:   "커스텀이 없고 정상 작동하는 경우",
			in:     "123,22;45.6",
			custom: "",
			rest:   "123,22;45.6",
		},
		{
			name:   "//만 있고 \n이 없는 경우",
			in:     "//.;123,22;45.6",
			custom: "",
			rest:   "//.;123,22;45.6",
		},
		{
			name:   "커스텀 문법은 있으나 구분자 없이 비어있는 경우",
			in:     "//\\n1,2,3",
			custom: "",
			rest:   "1,2,3",
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			c, rest, err := SearchCustomSeparator(tc.in)
			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
			if c != tc.custom {
				t.Fatalf("custom 불일치: 받은값 %q 예상값 %q", c, tc.custom)
			}
			if rest != tc.rest {
				t.Fatalf("rest 불일치: 받은값 %q 예상값 %q", rest, tc.rest)
			}
		})
	}
}
