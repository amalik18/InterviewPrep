// Union-Find (Disjoint Set Union) — path compression + union by rank.
// find: O(alpha(n)) amortized, union: O(alpha(n)) amortized,
// where alpha is the inverse Ackermann function (nearly constant).

public class UnionFind {

    private final int[] parent;
    private final int[] rank;

    public UnionFind(int n) {
        parent = new int[n];
        rank = new int[n];
        for (int i = 0; i < n; i++) {
            parent[i] = i;
        }
    }

    public int find(int x) {
        if (parent[x] != x) {
            parent[x] = find(parent[x]); // path compression
        }
        return parent[x];
    }

    public boolean union(int x, int y) {
        int px = find(x), py = find(y);
        if (px == py) return false;
        if (rank[px] < rank[py]) {
            int tmp = px; px = py; py = tmp;
        }
        parent[py] = px;
        if (rank[px] == rank[py]) {
            rank[px]++;
        }
        return true;
    }

    public static void main(String[] args) {
        UnionFind uf = new UnionFind(5);
        uf.union(0, 1);
        uf.union(2, 3);
        uf.union(1, 3);

        System.out.println("0 and 3 connected: " + (uf.find(0) == uf.find(3))); // true
        System.out.println("0 and 4 connected: " + (uf.find(0) == uf.find(4))); // false
    }
}
