package lc0994

// orangesRotting 用多源 BFS 按层扩散，原地修改网格。
func orangesRotting(grid [][]int) int {
	if len(grid) == 0 || len(grid[0]) == 0 {
		return 0
	}
	rows, cols := len(grid), len(grid[0])
	type cell struct{ row, col int }
	queue := make([]cell, 0)
	fresh := 0
	for r := range grid {
		for c := range grid[r] {
			switch grid[r][c] {
			case 2:
				queue = append(queue, cell{r, c})
			case 1:
				fresh++
			}
		}
	}
	if fresh == 0 {
		return 0
	}
	directions := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	minutes := 0
	for len(queue) > 0 && fresh > 0 {
		minutes++
		for size := len(queue); size > 0; size-- {
			current := queue[0]
			queue = queue[1:]
			for _, d := range directions {
				nr, nc := current.row+d[0], current.col+d[1]
				if nr < 0 || nr >= rows || nc < 0 || nc >= cols || grid[nr][nc] != 1 {
					continue
				}
				grid[nr][nc] = 2
				fresh--
				queue = append(queue, cell{nr, nc})
			}
		}
	}
	if fresh > 0 {
		return -1
	}
	return minutes
}

// orangesRottingDist 用多源 BFS 计算每个格子的最短感染时间，再取新鲜橘子的最大值。
func orangesRottingDist(grid [][]int) int {
	if len(grid) == 0 || len(grid[0]) == 0 {
		return 0
	}
	rows, cols := len(grid), len(grid[0])
	dist := make([][]int, rows)
	queue := make([][2]int, 0)
	fresh := 0
	for r := range grid {
		dist[r] = make([]int, cols)
		for c := range grid[r] {
			dist[r][c] = -1
			switch grid[r][c] {
			case 2:
				dist[r][c] = 0
				queue = append(queue, [2]int{r, c})
			case 1:
				fresh++
			}
		}
	}
	if fresh == 0 {
		return 0
	}
	directions := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	for head := 0; head < len(queue); head++ {
		current := queue[head]
		for _, d := range directions {
			nr, nc := current[0]+d[0], current[1]+d[1]
			if nr < 0 || nr >= rows || nc < 0 || nc >= cols || grid[nr][nc] != 1 || dist[nr][nc] != -1 {
				continue
			}
			dist[nr][nc] = dist[current[0]][current[1]] + 1
			queue = append(queue, [2]int{nr, nc})
		}
	}
	minutes := 0
	for r := range grid {
		for c := range grid[r] {
			if grid[r][c] != 1 {
				continue
			}
			if dist[r][c] == -1 {
				return -1
			}
			if dist[r][c] > minutes {
				minutes = dist[r][c]
			}
		}
	}
	return minutes
}
