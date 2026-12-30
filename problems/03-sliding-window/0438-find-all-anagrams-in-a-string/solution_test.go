package lc0438

import (
	"math/rand"
	"reflect"
	"testing"
)

func TestFindAnagrams(t *testing.T) {
	solvers := []struct {
		name string
		fn   func(string, string) []int
	}{
		{"arrayMatches", findAnagrams},
		{"hashCompare", findAnagramsHash},
	}
	cases := []struct {
		name string
		s, p string
		want []int
	}{
		{"example1", "cbaebabacd", "abc", []int{0, 6}},
		{"example2", "abab", "ab", []int{0, 1, 2}},
		{"whole string", "aa", "aa", []int{0}},
		{"single match", "a", "a", []int{0}},
		{"s empty", "", "a", []int{}},
		{"p empty", "a", "", []int{}},
		{"p longer than s", "a", "aa", []int{}},
		{"match at end", "baa", "aa", []int{1}},
		{"all same s", "aaaaaaaa", "aa", []int{0, 1, 2, 3, 4, 5, 6}},
		{"no match", "abcdef", "gh", []int{}},
		{"p repeated chars", "aabb", "abb", []int{1}},
		{"latin only", "abccba", "abc", []int{0, 3}},
	}
	for _, solver := range solvers {
		for _, tc := range cases {
			t.Run(solver.name+"/"+tc.name, func(t *testing.T) {
				got := solver.fn(tc.s, tc.p)
				if !reflect.DeepEqual(got, tc.want) {
					t.Fatalf("findAnagrams(%q, %q) = %v, want %v", tc.s, tc.p, got, tc.want)
				}
			})
		}
	}
}

// TestFindAnagramsDifferential 用固定种子随机生成 s 与 p，比较两种实现，
// 并用暴力枚举（排序后比较）校验每个起点。
func TestFindAnagramsDifferential(t *testing.T) {
	r := rand.New(rand.NewSource(20241203))
	alphabet := []byte("abc")
	for iter := 0; iter < 600; iter++ {
		s := randomString(r, alphabet, r.Intn(20))
		p := randomString(r, alphabet, r.Intn(4))
		got1 := findAnagrams(s, p)
		got2 := findAnagramsHash(s, p)
		want := bruteAnagrams(s, p)
		if !reflect.DeepEqual(got1, want) || !reflect.DeepEqual(got2, want) {
			t.Fatalf("s=%q p=%q: matched=%v hash=%v brute=%v", s, p, got1, got2, want)
		}
	}
}

func randomString(r *rand.Rand, alphabet []byte, n int) string {
	buf := make([]byte, n)
	for i := range buf {
		buf[i] = alphabet[r.Intn(len(alphabet))]
	}
	return string(buf)
}

func bruteAnagrams(s, p string) []int {
	result := []int{}
	if len(p) == 0 || len(p) > len(s) {
		return result
	}
	var want [26]int
	for i := range p {
		want[p[i]-'a']++
	}
	for i := 0; i+len(p) <= len(s); i++ {
		var have [26]int
		for j := i; j < i+len(p); j++ {
			have[s[j]-'a']++
		}
		if have == want {
			result = append(result, i)
		}
	}
	return result
}
