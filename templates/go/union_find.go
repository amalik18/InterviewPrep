// Union-Find (Disjoint Set Union) with path compression and union by rank.
// Time: nearly O(1) amortized per Find/Union operation.
package main

import "fmt"

// UnionFind represents the disjoint set union data structure.
type UnionFind struct {
	Parent []int
	Rank   []int
}

// NewUnionFind creates a new UnionFind with n elements (0 to n-1).
func NewUnionFind(n int) *UnionFind {
	parent := make([]int, n)
	rank := make([]int, n)
	for i := 0; i < n; i++ {
		parent[i] = i
	}
	return &UnionFind{Parent: parent, Rank: rank}
}

// Find returns the root representative of x with path compression.
func (uf *UnionFind) Find(x int) int {
	if uf.Parent[x] != x {
		uf.Parent[x] = uf.Find(uf.Parent[x]) // path compression
	}
	return uf.Parent[x]
}

// Union merges the sets containing x and y using union by rank.
// Returns true if a merge was performed, false if x and y were already in the same set.
func (uf *UnionFind) Union(x, y int) bool {
	px, py := uf.Find(x), uf.Find(y)
	if px == py {
		return false
	}
	if uf.Rank[px] < uf.Rank[py] {
		px, py = py, px
	}
	uf.Parent[py] = px
	if uf.Rank[px] == uf.Rank[py] {
		uf.Rank[px]++
	}
	return true
}

func main() {
	uf := NewUnionFind(5)
	fmt.Println(uf.Union(0, 1)) // true
	fmt.Println(uf.Union(2, 3)) // true
	fmt.Println(uf.Union(0, 3)) // true
	fmt.Println(uf.Union(0, 2)) // false (already connected)
	fmt.Println(uf.Find(3))     // same root as 0
}
