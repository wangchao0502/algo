// LeetCode 394. 字符串解码
package lc0394

// decodeString 用计数栈与起始位置栈，在单一输出缓冲区上原地展开重复片段：
// 遇到 '[' 记录当前输出长度，遇到 ']' 把该位置之后的片段再复制 k-1 份。
func decodeString(s string) string {
	out := make([]byte, 0, len(s))
	counts := make([]int, 0, len(s)/2)
	starts := make([]int, 0, len(s)/2)
	num := 0
	for i := range s {
		c := s[i]
		switch {
		case c >= '0' && c <= '9':
			num = num*10 + int(c-'0')
		case c == '[':
			counts = append(counts, num)
			starts = append(starts, len(out))
			num = 0
		case c == ']':
			k := counts[len(counts)-1]
			counts = counts[:len(counts)-1]
			start := starts[len(starts)-1]
			starts = starts[:len(starts)-1]
			patternLen := len(out) - start
			// 扫描时第一份已经写入 out，这里只需再追加 k-1 份。
			for j := 1; j < k; j++ {
				out = append(out, out[start:start+patternLen]...)
			}
		default:
			out = append(out, c)
		}
	}
	return string(out)
}

// decodeStringRecursive 递归下降：parse 解析到本层的 ']'，在共享输出缓冲区上展开。
func decodeStringRecursive(s string) string {
	out := make([]byte, 0, len(s))
	pos := 0
	var parse func()
	parse = func() {
		num := 0
		for pos < len(s) {
			c := s[pos]
			switch {
			case c >= '0' && c <= '9':
				num = num*10 + int(c-'0')
				pos++
			case c == '[':
				pos++ // 跳过 '['
				start := len(out)
				parse()
				pos++ // 跳过与这个 '[' 配对的 ']'
				patternLen := len(out) - start
				for j := 1; j < num; j++ {
					out = append(out, out[start:start+patternLen]...)
				}
				num = 0
			case c == ']':
				return
			default:
				out = append(out, c)
				pos++
			}
		}
	}
	parse()
	return string(out)
}
