package lc0763

import (
	"math/rand"
	"reflect"
	"testing"
)

// validPartition 检查每个字符的所有出现是否都落在同一个片段中。
func validPartition(runes []rune, parts []int) bool {
	n := len(runes)
	partOf := make([]int, n)
	pos := 0
	for p, length := range parts {
		for k := 0; k < length; k++ {
			partOf[pos] = p
			pos++
		}
	}
	if pos != n {
		return false
	}
	for i := range runes {
		for j := i + 1; j < n; j++ {
			if runes[i] == runes[j] && partOf[i] != partOf[j] {
				return false
			}
		}
	}
	return true
}

// partitionLabelsBrute 枚举所有切分方式，返回片段数最多的合法切分，仅用于小规模校验。
func partitionLabelsBrute(s string) []int {
	runes := []rune(s)
	n := len(runes)
	if n == 0 {
		return []int{}
	}
	var best []int
	for cuts := 0; cuts < 1<<(n-1); cuts++ {
		parts := make([]int, 0)
		start := 0
		for i := 0; i < n-1; i++ {
			if cuts&(1<<i) != 0 {
				parts = append(parts, i-start+1)
				start = i + 1
			}
		}
		parts = append(parts, n-start)
		if validPartition(runes, parts) && len(parts) > len(best) {
			best = parts
		}
	}
	return best
}

func TestPartitionLabels(t *testing.T) {
	cases := []struct {
		name string
		s    string
		want []int
	}{
		{"classic", "ababcbacadefegdehijhklij", []int{9, 7, 8}},
		{"single-char", "a", []int{1}},
		{"empty", "", []int{}},
		{"all-same", "aaaa", []int{4}},
		{"all-distinct", "abc", []int{1, 1, 1}},
		{"nested", "eccer", []int{4, 1}},
		{"two-groups", "abacdc", []int{3, 3}},
		{"repeated-pattern", "abcabc", []int{6}},
		{"pair", "abab", []int{4}},
		{"unicode", "a你b你c", []int{1, 3, 1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := partitionLabels(tc.s); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("partitionLabels(%q) = %v, want %v", tc.s, got, tc.want)
			}
			if got := partitionLabelsMerge(tc.s); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("partitionLabelsMerge(%q) = %v, want %v", tc.s, got, tc.want)
			}
		})
	}
}

func TestPartitionLabelsDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(2024763))
	alphabets := [][]rune{[]rune("ab"), []rune("abc"), []rune("abcd")}
	for iter := 0; iter < 400; iter++ {
		alphabet := alphabets[rng.Intn(len(alphabets))]
		n := rng.Intn(11)
		runes := make([]rune, n)
		for i := range runes {
			runes[i] = alphabet[rng.Intn(len(alphabet))]
		}
		s := string(runes)
		want := partitionLabelsBrute(s)
		if got := partitionLabels(s); !reflect.DeepEqual(got, want) {
			t.Fatalf("iter %d: partitionLabels(%q) = %v, want %v", iter, s, got, want)
		}
		if got := partitionLabelsMerge(s); !reflect.DeepEqual(got, want) {
			t.Fatalf("iter %d: partitionLabelsMerge(%q) = %v, want %v", iter, s, got, want)
		}
	}
}
