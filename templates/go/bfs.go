// BFS (Breadth-First Search) on a graph represented as an adjacency list.
// Visits all reachable nodes from start using a queue.
// Time: O(V + E), Space: O(V)
package main

import "fmt"

func bfs(graph map[int][]int, start int) map[int]bool {
	visited := map[int]bool{start: true}
	queue := []int{start}
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		for _, neighbor := range graph[node] {
			if !visited[neighbor] {
				visited[neighbor] = true
				queue = append(queue, neighbor)
			}
		}
	}
	return visited
}

func main() {
	graph := map[int][]int{
		0: {1, 2},
		1: {0, 3},
		2: {0, 3},
		3: {1, 2},
	}
	visited := bfs(graph, 0)
	fmt.Println(visited) // map[0:true 1:true 2:true 3:true]
}
