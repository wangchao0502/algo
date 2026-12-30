package lc0049

import (
	"math/rand"
	"reflect"
	"slices"
	"strings"
	"testing"
)

var groupAnagramsImpls = []struct {
	name string
	fn   func([]string) [][]string
}{
	{"groupAnagrams", groupAnagrams},
	{"groupAnagramsByCount", groupAnagramsByCount},
}

// canonicalGroups 对组内字符串排序、再按字典序排列各组，消除顺序差异后比较。
func canonicalGroups(groups [][]string) [][]string {
	out := make([][]string, len(groups))
	for i, group := range groups {
		out[i] = append([]string(nil), group...)
		slices.Sort(out[i])
	}
	slices.SortFunc(out, func(a, b []string) int { return slices.Compare(a, b) })
	return out
}

func anagramKey(s string) string {
	b := []byte(s)
	slices.Sort(b)
	return string(b)
}

func TestGroupAnagrams(t *testing.T) {
	tests := []struct {
		name string
		strs []string
		want [][]string
	}{
		{"示例", []string{"eat", "tea", "tan", "ate", "nat", "bat"}, [][]string{{"ate", "eat", "tea"}, {"bat"}, {"nat", "tan"}}},
		{"空字符串", []string{""}, [][]string{{""}}},
		{"单字符", []string{"a"}, [][]string{{"a"}}},
		{"空输入", []string{}, [][]string{}},
		{"三个异位词", []string{"abc", "cba", "bac"}, [][]string{{"abc", "bac", "cba"}}},
		{"不同长度", []string{"ab", "ba", "abc"}, [][]string{{"ab", "ba"}, {"abc"}}},
		{"互不相关", []string{"a", "b", "c"}, [][]string{{"a"}, {"b"}, {"c"}}},
		{"重复字符串", []string{"a", "a"}, [][]string{{"a", "a"}}},
		{"重复空字符串", []string{"", ""}, [][]string{{"", ""}}},
		{"四个相同字母", []string{"abcd", "dcba", "abdc", "badc", "abcd"}, [][]string{{"abcd", "abcd", "abdc", "badc", "dcba"}}},
		{"长度不同不混组", []string{"abc", "ab"}, [][]string{{"ab"}, {"abc"}}},
	}
	for _, impl := range groupAnagramsImpls {
		for _, tc := range tests {
			t.Run(impl.name+"/"+tc.name, func(t *testing.T) {
				original := append([]string(nil), tc.strs...)
				got := impl.fn(tc.strs)
				if !reflect.DeepEqual(canonicalGroups(got), canonicalGroups(tc.want)) {
					t.Fatalf("strs=%v: got %v, want %v", tc.strs, got, tc.want)
				}
				if !slices.Equal(tc.strs, original) {
					t.Fatalf("strs=%v: 输入被修改为 %v", original, tc.strs)
				}
			})
		}
	}
}

// TestGroupAnagramsRandomized 用固定随机种子比较两种实现，并检查：
// 分组的字符串一定互为异位词、每个输入字符串恰好出现一次、组顺序不影响结果。
func TestGroupAnagramsRandomized(t *testing.T) {
	rng := rand.New(rand.NewSource(49))
	for iter := 0; iter < 300; iter++ {
		n := rng.Intn(13)
		strs := make([]string, n)
		for i := range strs {
			var b strings.Builder
			for j := 0; j < rng.Intn(6); j++ {
				b.WriteByte(byte('a' + rng.Intn(4)))
			}
			strs[i] = b.String()
		}

		want := canonicalGroups(groupAnagramsImpls[0].fn(strs))
		for _, impl := range groupAnagramsImpls {
			got := impl.fn(strs)
			if !reflect.DeepEqual(canonicalGroups(got), want) {
				t.Fatalf("%s: strs=%v: got %v, want %v", impl.name, strs, got, want)
			}

			var flat []string
			for _, group := range got {
				if len(group) == 0 {
					t.Fatalf("%s: strs=%v: 出现空分组", impl.name, strs)
				}
				key := anagramKey(group[0])
				for _, s := range group {
					if anagramKey(s) != key {
						t.Fatalf("%s: strs=%v: 分组 %v 内存在不是异位词的字符串 %q", impl.name, strs, group, s)
					}
					flat = append(flat, s)
				}
			}
			slices.Sort(flat)
			sortedInput := append([]string(nil), strs...)
			slices.Sort(sortedInput)
			if !slices.Equal(flat, sortedInput) {
				t.Fatalf("%s: strs=%v: 分组展平后为 %v，与输入不一致", impl.name, strs, flat)
			}
		}
	}
}
