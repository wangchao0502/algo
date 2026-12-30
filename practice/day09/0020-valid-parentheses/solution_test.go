package practice

import (
	"math/rand"
	"strings"
	"testing"
)

func TestIsValid(t *testing.T) {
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
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isValid(tc.s); got != tc.want {
				t.Fatalf("isValid(%q) = %v, want %v", tc.s, got, tc.want)
			}
		})
	}
}

// TestIsValidDifferential 用固定种子生成随机括号串，与反复删除相邻匹配对的暴力归约对拍。
func TestIsValidDifferential(t *testing.T) {
	r := rand.New(rand.NewSource(20241203))
	alphabet := []byte("()[]{}")
	for range 800 {
		n := r.Intn(11)
		buf := make([]byte, n)
		for i := range buf {
			buf[i] = alphabet[r.Intn(len(alphabet))]
		}
		s := string(buf)

		got := isValid(s)
		want := bruteIsValid(s)
		if got != want {
			t.Fatalf("isValid(%q) = %v, want %v", s, got, want)
		}
	}
}

func bruteIsValid(s string) bool {
	replacer := strings.NewReplacer("()", "", "[]", "", "{}", "")
	for {
		next := replacer.Replace(s)
		if next == s {
			return s == ""
		}
		s = next
	}
}
