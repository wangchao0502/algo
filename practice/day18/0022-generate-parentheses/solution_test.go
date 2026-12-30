package practice

import (
	"reflect"
	"sort"
	"testing"
)

func TestGenerateParenthesis(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want []string
	}{
		{"零对括号", 0, []string{""}},
		{"一对括号", 1, []string{"()"}},
		{"两对括号", 2, []string{"(())", "()()"}},
		{"三对括号", 3, []string{"((()))", "(()())", "(())()", "()(())", "()()()"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateParenthesis(tt.n)
			sort.Strings(got)
			want := append([]string(nil), tt.want...)
			sort.Strings(want)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("generateParenthesis(%d) = %v, want %v", tt.n, got, tt.want)
			}
		})
	}
}

func isBalancedParentheses(s string, pairs int) bool {
	if len(s) != 2*pairs {
		return false
	}
	open, close := 0, 0
	for i := range s {
		switch s[i] {
		case '(':
			open++
		case ')':
			close++
		default:
			return false
		}
		if close > open {
			return false
		}
	}
	return open == pairs && close == pairs
}

// bruteParentheses 枚举全部 2^(2n) 个括号串并筛选合法者，作为对拍参照。
func bruteParentheses(n int) []string {
	result := make([]string, 0)
	for mask := 0; mask < 1<<(2*n); mask++ {
		candidate := make([]byte, 2*n)
		for i := range candidate {
			if mask&(1<<i) != 0 {
				candidate[i] = '('
			} else {
				candidate[i] = ')'
			}
		}
		if isBalancedParentheses(string(candidate), n) {
			result = append(result, string(candidate))
		}
	}
	return result
}

// TestGenerateParenthesisProperties 校验结果数量为卡特兰数、无重复、每个串合法，并与暴力枚举一致。
func TestGenerateParenthesisProperties(t *testing.T) {
	catalan := []int{1, 1, 2, 5, 14, 42, 132, 429}
	for n := 0; n <= 7; n++ {
		got := generateParenthesis(n)
		sort.Strings(got)
		want := bruteParentheses(n)
		sort.Strings(want)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("n=%d: generateParenthesis = %v, want %v", n, got, want)
		}
		if len(got) != catalan[n] {
			t.Fatalf("n=%d: 结果数量 = %d, want %d", n, len(got), catalan[n])
		}
		seen := make(map[string]struct{}, len(got))
		for _, s := range got {
			if _, ok := seen[s]; ok {
				t.Fatalf("n=%d: 结果重复 %q", n, s)
			}
			seen[s] = struct{}{}
			if !isBalancedParentheses(s, n) {
				t.Fatalf("n=%d: %q 不是合法的括号串", n, s)
			}
		}
	}
}
