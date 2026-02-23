// DFS (Depth-First Search) on a graph represented as an adjacency list.
// Includes both iterative (stack-based) and recursive implementations.
// Time: O(V + E), Space: O(V)
package main

import "fmt"

func dfsIterative(graph map[int][]int, start int) map[int]bool {
	visited := map[int]bool{}
	stack := []int{start}
	for len(stack) > 0 {
		node := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if visited[node] {
			continue
		}
		visited[node] = true
		for _, neighbor := range graph[node] {
			if !visited[neighbor] {
				stack = append(stack, neighbor)
			}
		}
	}
	return visited
}

func dfsRecursive(graph map[int][]int, node int, visited map[int]bool) map[int]bool {
	if visited == nil {
		visited = map[int]bool{}
	}
	visited[node] = true
	for _, neighbor := range graph[node] {
		if !visited[neighbor] {
			dfsRecursive(graph, neighbor, visited)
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
	fmt.Println(dfsIterative(graph, 0))        // map[0:true 1:true 2:true 3:true]
	fmt.Println(dfsRecursive(graph, 0, nil))    // map[0:true 1:true 2:true 3:true]
}
