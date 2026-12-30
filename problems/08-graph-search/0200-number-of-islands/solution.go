package lc0200

// numIslands 使用 DFS 淹没每座岛屿。
func numIslands(grid [][]byte) int {
	if len(grid) == 0 || len(grid[0]) == 0 {
		return 0
	}
	rows, cols := len(grid), len(grid[0])
	var sink func(r, c int)
	sink = func(r, c int) {
		if r < 0 || r >= rows || c < 0 || c >= cols || grid[r][c] != '1' {
			return
		}
		grid[r][c] = '0'
		sink(r+1, c)
		sink(r-1, c)
		sink(r, c+1)
		sink(r, c-1)
	}
	islands := 0
	for r := range grid {
		for c := range grid[r] {
			if grid[r][c] == '1' {
				islands++
				sink(r, c)
			}
		}
	}
	return islands
}

// numIslandsBFS 使用 BFS 淹没每座岛屿。
func numIslandsBFS(grid [][]byte) int {
	if len(grid) == 0 || len(grid[0]) == 0 {
		return 0
	}
	rows, cols := len(grid), len(grid[0])
	directions := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	islands := 0
	queue := make([][2]int, 0, rows*cols)
	for r := range grid {
		for c := range grid[r] {
			if grid[r][c] != '1' {
				continue
			}
			islands++
			grid[r][c] = '0'
			queue = append(queue[:0], [2]int{r, c})
			for len(queue) > 0 {
				current := queue[0]
				queue = queue[1:]
				for _, d := range directions {
					nr, nc := current[0]+d[0], current[1]+d[1]
					if nr < 0 || nr >= rows || nc < 0 || nc >= cols || grid[nr][nc] != '1' {
						continue
					}
					grid[nr][nc] = '0'
					queue = append(queue, [2]int{nr, nc})
				}
			}
		}
	}
	return islands
}
