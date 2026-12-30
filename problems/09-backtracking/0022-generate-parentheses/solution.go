package lc0022

// generateParenthesis 用回溯构造所有由 n 对括号组成的合法串。
func generateParenthesis(n int) []string {
	result := make([]string, 0)
	path := make([]byte, 0, 2*n)
	var dfs func(open, close int)
	dfs = func(open, close int) {
		if len(path) == 2*n {
			result = append(result, string(path))
			return
		}
		if open < n {
			path = append(path, '(')
			dfs(open+1, close)
			path = path[:len(path)-1]
		}
		if close < open {
			path = append(path, ')')
			dfs(open, close+1)
			path = path[:len(path)-1]
		}
	}
	dfs(0, 0)
	return result
}

type parenState struct {
	text        string
	open, close int
}

// generateParenthesisIterative 用队列逐层扩展所有合法前缀。
func generateParenthesisIterative(n int) []string {
	result := make([]string, 0)
	queue := []parenState{{}}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		if len(current.text) == 2*n {
			result = append(result, current.text)
			continue
		}
		if current.open < n {
			queue = append(queue, parenState{
				text:  current.text + "(",
				open:  current.open + 1,
				close: current.close,
			})
		}
		if current.close < current.open {
			queue = append(queue, parenState{
				text:  current.text + ")",
				open:  current.open,
				close: current.close + 1,
			})
		}
	}
	return result
}
