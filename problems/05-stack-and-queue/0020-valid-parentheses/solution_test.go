package lc0020

import (
	"math/rand"
	"testing"
)

func TestIsValid(t *testing.T) {
	solvers := []struct {
		name string
		fn   func(string) bool
	}{
		{"stack", isValid},
		{"replace", isValidReplace},
	}
	cases := []struct {
		name string
		s    string
		want bool
	}{
		{"empty", "", true},
		{"single pair", "()", true},
		{"multiple pairs", "()[]{}", true},
		{"wrong type", "(]", false},
		{"interleaved", "([)]", false},
		{"nested", "{[]}", true},
		{"open only", "(", false},
		{"close only", ")", false},
		{"open open", "((", false},
		{"close open", ")(", false},
		{"deep nested", "{[()]}", true},
		{"mixed order", "(([]){})", true},
		{"extra close", "())", false},
		{"prefix ok suffix bad", "()[]{", false},
		{"mismatched order", "(){}}{", false},
		{"only brackets left", "[", false},
	}
	for _, solver := range solvers {
		for _, tc := range cases {
			t.Run(solver.name+"/"+tc.name, func(t *testing.T) {
				if got := solver.fn(tc.s); got != tc.want {
					t.Fatalf("isValid(%q) = %v, want %v", tc.s, got, tc.want)
				}
			})
		}
	}
}

// TestIsValidDifferential 用固定种子生成随机括号串，比较栈、替换归约两种实现。
func TestIsValidDifferential(t *testing.T) {
	r := rand.New(rand.NewSource(20241203))
	alphabet := []byte("()[]{}")
	for iter := 0; iter < 800; iter++ {
		n := r.Intn(11)
		buf := make([]byte, n)
		for i := range buf {
			buf[i] = alphabet[r.Intn(len(alphabet))]
		}
		s := string(buf)
		got1 := isValid(s)
		got2 := isValidReplace(s)
		if got1 != got2 {
			t.Fatalf("isValid(%q): stack=%v, replace=%v", s, got1, got2)
		}
	}
}
