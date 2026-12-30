package lc0022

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
	impls := []struct {
		name string
		fn   func(int) []string
	}{
		{"generateParenthesis", generateParenthesis},
		{"generateParenthesisIterative", generateParenthesisIterative},
	}
	for _, impl := range impls {
		for _, tt := range tests {
			t.Run(impl.name+"/"+tt.name, func(t *testing.T) {
				got := impl.fn(tt.n)
				sort.Strings(got)
				want := append([]string(nil), tt.want...)
				sort.Strings(want)
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("%s(%d) = %v, want %v", impl.name, tt.n, got, tt.want)
				}
			})
		}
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

// TestGenerateParenthesisProperties 校验结果数量为卡特兰数、无重复、每个串合法，且两种实现一致。
func TestGenerateParenthesisProperties(t *testing.T) {
	catalan := []int{1, 1, 2, 5, 14, 42, 132, 429}
	for n := 0; n <= 7; n++ {
		first := generateParenthesis(n)
		second := generateParenthesisIterative(n)
		sort.Strings(first)
		sort.Strings(second)
		if !reflect.DeepEqual(first, second) {
			t.Fatalf("n=%d: generateParenthesis = %v, generateParenthesisIterative = %v", n, first, second)
		}
		if len(first) != catalan[n] {
			t.Fatalf("n=%d: 结果数量 = %d, want %d", n, len(first), catalan[n])
		}
		seen := make(map[string]struct{}, len(first))
		for _, s := range first {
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
