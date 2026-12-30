package lc0547

// findCircleNum 用 DFS 统计无向图的连通分量数。
func findCircleNum(isConnected [][]int) int {
	n := len(isConnected)
	visited := make([]bool, n)
	var dfs func(city int)
	dfs = func(city int) {
		visited[city] = true
		for next := range isConnected[city] {
			if isConnected[city][next] == 1 && !visited[next] {
				dfs(next)
			}
		}
	}
	provinces := 0
	for city := range isConnected {
		if !visited[city] {
			provinces++
			dfs(city)
		}
	}
	return provinces
}

// findCircleNumUnionFind 用带路径压缩和按秩合并的并查集统计连通分量数。
func findCircleNumUnionFind(isConnected [][]int) int {
	n := len(isConnected)
	parent := make([]int, n)
	rank := make([]int, n)
	for i := range parent {
		parent[i] = i
	}
	find := func(x int) int {
		for parent[x] != x {
			parent[x] = parent[parent[x]]
			x = parent[x]
		}
		return x
	}
	provinces := n
	for i := range isConnected {
		for j := i + 1; j < n; j++ {
			if isConnected[i][j] != 1 {
				continue
			}
			rootI, rootJ := find(i), find(j)
			if rootI == rootJ {
				continue
			}
			if rank[rootI] < rank[rootJ] {
				rootI, rootJ = rootJ, rootI
			}
			parent[rootJ] = rootI
			if rank[rootI] == rank[rootJ] {
				rank[rootI]++
			}
			provinces--
		}
	}
	return provinces
}
