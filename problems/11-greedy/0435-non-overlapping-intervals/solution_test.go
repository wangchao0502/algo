package lc0435

import (
	"math/rand"
	"reflect"
	"testing"
)

// maxNonOverlappingBrute 枚举区间子集，判断两两不重叠，返回最多保留数量。
func maxNonOverlappingBrute(intervals [][]int) int {
	n := len(intervals)
	best := 0
	for mask := 0; mask < 1<<n; mask++ {
		count := 0
		ok := true
		for i := 0; i < n && ok; i++ {
			if mask&(1<<i) == 0 {
				continue
			}
			count++
			for j := i + 1; j < n; j++ {
				if mask&(1<<j) == 0 {
					continue
				}
				// 半开区间 [start, end)：b.start < a.end 且 a.start < b.end 才算重叠。
				if intervals[i][0] < intervals[j][1] && intervals[j][0] < intervals[i][1] {
					ok = false
					break
				}
			}
		}
		if ok && count > best {
			best = count
		}
	}
	return best
}

func deepCopyIntervals(intervals [][]int) [][]int {
	if intervals == nil {
		return nil
	}
	cp := make([][]int, len(intervals))
	for i, iv := range intervals {
		cp[i] = append([]int(nil), iv...)
	}
	return cp
}

func TestEraseOverlapIntervals(t *testing.T) {
	cases := []struct {
		name      string
		intervals [][]int
		want      int
	}{
		{"classic", [][]int{{1, 2}, {2, 3}, {3, 4}, {1, 3}}, 1},
		{"all-overlap", [][]int{{1, 2}, {1, 2}, {1, 2}}, 2},
		{"none-overlap", [][]int{{1, 2}, {2, 3}}, 0},
		{"single", [][]int{{1, 2}}, 0},
		{"empty", nil, 0},
		{"one-big-overlaps-many", [][]int{{1, 100}, {2, 3}, {4, 5}, {6, 7}}, 1},
		{"touching-endpoints", [][]int{{1, 2}, {2, 3}, {3, 4}, {4, 5}}, 0},
		{"nested", [][]int{{1, 10}, {2, 3}, {4, 5}}, 1},
		{"negative-coordinates", [][]int{{-5, -3}, {-4, -1}, {-3, 0}}, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			original := deepCopyIntervals(tc.intervals)
			if got := eraseOverlapIntervals(tc.intervals); got != tc.want {
				t.Errorf("eraseOverlapIntervals(%v) = %d, want %d", tc.intervals, got, tc.want)
			}
			if !reflect.DeepEqual(tc.intervals, original) {
				t.Errorf("eraseOverlapIntervals modified input: got %v, want unchanged %v", tc.intervals, original)
			}
			if got := eraseOverlapIntervalsDP(tc.intervals); got != tc.want {
				t.Errorf("eraseOverlapIntervalsDP(%v) = %d, want %d", tc.intervals, got, tc.want)
			}
			if !reflect.DeepEqual(tc.intervals, original) {
				t.Errorf("eraseOverlapIntervalsDP modified input: got %v, want unchanged %v", tc.intervals, original)
			}
		})
	}
}

func TestEraseOverlapIntervalsDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(2024435))
	for iter := 0; iter < 400; iter++ {
		n := rng.Intn(11) // 保证 2^n 子集枚举可行
		intervals := make([][]int, n)
		for i := range intervals {
			start := rng.Intn(20) - 10
			intervals[i] = []int{start, start + 1 + rng.Intn(6)}
		}
		want := n - maxNonOverlappingBrute(intervals)
		if got := eraseOverlapIntervals(intervals); got != want {
			t.Fatalf("iter %d: eraseOverlapIntervals(%v) = %d, want %d", iter, intervals, got, want)
		}
		if got := eraseOverlapIntervalsDP(intervals); got != want {
			t.Fatalf("iter %d: eraseOverlapIntervalsDP(%v) = %d, want %d", iter, intervals, got, want)
		}
	}
}
