package lc0207

// canFinish 用 Kahn 拓扑排序判断课程依赖图是否有环。
func canFinish(numCourses int, prerequisites [][]int) bool {
	adjacency := make([][]int, numCourses)
	indegree := make([]int, numCourses)
	for _, prerequisite := range prerequisites {
		course, required := prerequisite[0], prerequisite[1]
		adjacency[required] = append(adjacency[required], course)
		indegree[course]++
	}
	queue := make([]int, 0, numCourses)
	for course := range indegree {
		if indegree[course] == 0 {
			queue = append(queue, course)
		}
	}
	finished := 0
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		finished++
		for _, next := range adjacency[current] {
			indegree[next]--
			if indegree[next] == 0 {
				queue = append(queue, next)
			}
		}
	}
	return finished == numCourses
}

// canFinishDFS 用三色标记的 DFS 判断有向图中是否存在环。
func canFinishDFS(numCourses int, prerequisites [][]int) bool {
	adjacency := make([][]int, numCourses)
	for _, prerequisite := range prerequisites {
		course, required := prerequisite[0], prerequisite[1]
		adjacency[required] = append(adjacency[required], course)
	}
	// state: 0 未访问，1 在当前递归栈中，2 已完成。
	state := make([]int, numCourses)
	var hasCycle func(course int) bool
	hasCycle = func(course int) bool {
		if state[course] == 1 {
			return true
		}
		if state[course] == 2 {
			return false
		}
		state[course] = 1
		for _, next := range adjacency[course] {
			if hasCycle(next) {
				return true
			}
		}
		state[course] = 2
		return false
	}
	for course := range state {
		if state[course] == 0 && hasCycle(course) {
			return false
		}
	}
	return true
}
