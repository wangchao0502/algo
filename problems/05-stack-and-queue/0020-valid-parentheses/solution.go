// LeetCode 20. 有效的括号
package lc0020

import "strings"

// isValid 用栈存放“尚未匹配的右括号期望”，一次扫描完成匹配。
func isValid(s string) bool {
	stack := make([]byte, 0, len(s)/2+1)
	for i := range s {
		switch s[i] {
		case '(':
			stack = append(stack, ')')
		case '[':
			stack = append(stack, ']')
		case '{':
			stack = append(stack, '}')
		default:
			if len(stack) == 0 || stack[len(stack)-1] != s[i] {
				return false
			}
			stack = stack[:len(stack)-1]
		}
	}
	return len(stack) == 0
}

var bracketReplacer = strings.NewReplacer("()", "", "[]", "", "{}", "")

// isValidReplace 反复删除相邻的成对括号，直到无法再删；最终为空串则合法。
// 这条路径把括号匹配看成“归约”，直观但最坏为 O(n^2)。
func isValidReplace(s string) bool {
	for {
		next := bracketReplacer.Replace(s)
		if next == s {
			return s == ""
		}
		s = next
	}
}
