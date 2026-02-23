# Interview Prep Repository Scaffold — Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Scaffold the full interview prep repository with directory structure, starter notes, code templates, pattern guides, and tracking files.

**Architecture:** Topic-first organization with separate patterns/templates reference library, company-specific prep folders, and progress tracking. Plain files only — markdown, Python, Java.

**Tech Stack:** Markdown, Python, Java

---

### Task 1: Root Files

**Files:**
- Create: `README.md`
- Create: `.gitignore`
- Create: `progress.md`

**Step 1: Create `.gitignore`**

```
# OS
.DS_Store
Thumbs.db

# IDEs
.idea/
.vscode/
*.swp
*.swo
*~

# Compiled
*.class
*.pyc
__pycache__/

# Misc
.env
```

**Step 2: Create `progress.md`**

```markdown
# Study Progress

## Topic Tracker

| Topic | Problems Solved | Confidence (1-5) | Last Studied |
|-------|:-:|:-:|:-:|
| Arrays & Strings | 0 | - | - |
| Linked Lists | 0 | - | - |
| Stacks & Queues | 0 | - | - |
| Hash Maps | 0 | - | - |
| Trees | 0 | - | - |
| Graphs | 0 | - | - |
| Heaps & Priority Queues | 0 | - | - |
| Dynamic Programming | 0 | - | - |
| Sorting & Searching | 0 | - | - |
| Backtracking | 0 | - | - |
| Greedy | 0 | - | - |
| Bit Manipulation | 0 | - | - |
| Math & Geometry | 0 | - | - |
| Intervals | 0 | - | - |
| Sliding Window | 0 | - | - |
| Two Pointers | 0 | - | - |
| Tries | 0 | - | - |
| Union Find | 0 | - | - |
| System Design | 0 | - | - |
| OO Design | 0 | - | - |
| Behavioral | 0 | - | - |
```

**Step 3: Create `README.md`**

```markdown
# Interview Prep

Systematic preparation for software engineering interviews.

**Languages:** Python, Java/C++

## Structure

- **[topics/](topics/)** — Study material organized by DSA topic
- **[patterns/](patterns/)** — Algorithmic pattern guides (when/how to apply)
- **[templates/](templates/)** — Copy-paste code skeletons per language
- **[companies/](companies/)** — Company-specific prep and notes
- **[progress.md](progress.md)** — Track what you've studied and confidence levels

## Topics

| Category | Topics |
|----------|--------|
| Linear | Arrays & Strings, Linked Lists, Stacks & Queues |
| Hashing | Hash Maps |
| Trees & Graphs | Trees, Graphs, Tries, Union Find |
| Sorting & Searching | Sorting & Searching, Binary Search |
| Techniques | Sliding Window, Two Pointers, Backtracking, Greedy |
| Advanced | Dynamic Programming, Bit Manipulation, Heaps |
| Other | Math & Geometry, Intervals |
| Design | System Design, OO Design |
| Soft Skills | Behavioral |

## How to Use

1. Pick a topic from `topics/`
2. Read `notes.md` for concepts and patterns
3. Solve problems — save solutions in `problems/<problem-name>/`
4. Add a `README.md` per problem with your approach and complexity analysis
5. Update `progress.md` as you go
6. Build up `patterns/` and `templates/` as you discover reusable techniques
```

**Step 4: Verify** — confirm all three files exist at root.

**Step 5: Commit**

```bash
git add .gitignore README.md progress.md
git commit -m "Add root files: README, progress tracker, gitignore"
```

---

### Task 2: Topic Directories with Starter Notes

**Files:**
- Create: `topics/<each-topic>/notes.md`
- Create: `topics/<each-topic>/problems/.gitkeep`

Create all 21 topic directories. Each gets a `notes.md` with a starter template and an empty `problems/` dir.

**Step 1: Create all topic directories and `.gitkeep` files**

Create these directories, each with `problems/.gitkeep`:

```
topics/arrays-and-strings/
topics/linked-lists/
topics/stacks-and-queues/
topics/hash-maps/
topics/trees/
topics/graphs/
topics/heaps-and-priority-queues/
topics/dynamic-programming/
topics/sorting-and-searching/
topics/backtracking/
topics/greedy/
topics/bit-manipulation/
topics/math-and-geometry/
topics/intervals/
topics/sliding-window/
topics/two-pointers/
topics/tries/
topics/union-find/
topics/system-design/
topics/object-oriented-design/
topics/behavioral/
```

**Step 2: Create `notes.md` template for each topic**

Each `topics/<topic>/notes.md` should follow this template (customize the title):

```markdown
# <Topic Name>

## Key Concepts

-

## Common Patterns

-

## Complexity Reference

| Operation | Time | Space |
|-----------|------|-------|
| | | |

## Tips & Edge Cases

-

## Resources

-
```

For `topics/behavioral/`, use a different template:

```markdown
# Behavioral Interview Prep

## STAR Method

- **Situation**: Set the context
- **Task**: What was your responsibility
- **Action**: What you specifically did
- **Result**: What happened, ideally with metrics

## Common Question Themes

- Leadership & influence
- Conflict resolution
- Failure & learning
- Technical decision-making
- Teamwork & collaboration

## Tips

- Prepare 5-8 stories that can be adapted to many questions
- Always quantify results when possible
- Keep stories to 2-3 minutes
- Practice aloud
```

**Step 3: Create behavioral stories directory**

Create `topics/behavioral/stories/` with these starter files:

- `leadership.md`
- `conflict-resolution.md`
- `failure-and-learning.md`
- `technical-decision.md`
- `teamwork.md`

Each story file:

```markdown
# <Theme>

## Story 1: [Title]

**Situation:**

**Task:**

**Action:**

**Result:**

---
```

**Step 4: Verify** — confirm all 21 topic dirs have `notes.md` and `problems/.gitkeep`.

**Step 5: Commit**

```bash
git add topics/
git commit -m "Add topic directories with starter notes"
```

---

### Task 3: Patterns Library

**Files:**
- Create: `patterns/<each-pattern>.md`

**Step 1: Create all pattern files**

Create these 14 pattern files in `patterns/`:

Each pattern file follows this template:

```markdown
# <Pattern Name>

## When to Use

-

## How It Works

1.

## Template

```python
# Python template
```

```java
// Java template
```

## Example Problem

**Problem:**

**Solution:**

## Complexity

- **Time:**
- **Space:**
```

Pattern files to create:

1. `sliding-window.md`
2. `two-pointers.md`
3. `fast-slow-pointers.md`
4. `merge-intervals.md`
5. `cyclic-sort.md`
6. `bfs.md`
7. `dfs.md`
8. `binary-search-variations.md`
9. `top-k-elements.md`
10. `topological-sort.md`
11. `dynamic-programming-patterns.md`
12. `backtracking-template.md`
13. `monotonic-stack.md`
14. `trie-operations.md`

**Step 2: Verify** — confirm all 14 files exist in `patterns/`.

**Step 3: Commit**

```bash
git add patterns/
git commit -m "Add pattern guide templates"
```

---

### Task 4: Code Templates

**Files:**
- Create: `templates/python/*.py`
- Create: `templates/java/*.java`

**Step 1: Create Python templates**

`templates/python/binary-search.py`:
```python
def binary_search(arr, target):
    lo, hi = 0, len(arr) - 1
    while lo <= hi:
        mid = (lo + hi) // 2
        if arr[mid] == target:
            return mid
        elif arr[mid] < target:
            lo = mid + 1
        else:
            hi = mid - 1
    return -1
```

`templates/python/bfs.py`:
```python
from collections import deque

def bfs(graph, start):
    visited = set([start])
    queue = deque([start])
    while queue:
        node = queue.popleft()
        for neighbor in graph[node]:
            if neighbor not in visited:
                visited.add(neighbor)
                queue.append(neighbor)
    return visited
```

`templates/python/dfs.py`:
```python
def dfs_iterative(graph, start):
    visited = set()
    stack = [start]
    while stack:
        node = stack.pop()
        if node in visited:
            continue
        visited.add(node)
        for neighbor in graph[node]:
            if neighbor not in visited:
                stack.append(neighbor)
    return visited


def dfs_recursive(graph, node, visited=None):
    if visited is None:
        visited = set()
    visited.add(node)
    for neighbor in graph[node]:
        if neighbor not in visited:
            dfs_recursive(graph, neighbor, visited)
    return visited
```

`templates/python/sliding-window.py`:
```python
def sliding_window(arr, k):
    """Fixed-size sliding window template."""
    window_sum = sum(arr[:k])
    max_sum = window_sum
    for i in range(k, len(arr)):
        window_sum += arr[i] - arr[i - k]
        max_sum = max(max_sum, window_sum)
    return max_sum


def variable_sliding_window(s):
    """Variable-size sliding window template."""
    left = 0
    result = 0
    window = {}  # or other state
    for right in range(len(s)):
        # expand window: add s[right]
        while left <= right:  # window invalid condition
            # shrink window: remove s[left]
            left += 1
        result = max(result, right - left + 1)
    return result
```

`templates/python/union-find.py`:
```python
class UnionFind:
    def __init__(self, n):
        self.parent = list(range(n))
        self.rank = [0] * n

    def find(self, x):
        if self.parent[x] != x:
            self.parent[x] = self.find(self.parent[x])  # path compression
        return self.parent[x]

    def union(self, x, y):
        px, py = self.find(x), self.find(y)
        if px == py:
            return False
        if self.rank[px] < self.rank[py]:
            px, py = py, px
        self.parent[py] = px
        if self.rank[px] == self.rank[py]:
            self.rank[px] += 1
        return True
```

`templates/python/trie.py`:
```python
class TrieNode:
    def __init__(self):
        self.children = {}
        self.is_end = False


class Trie:
    def __init__(self):
        self.root = TrieNode()

    def insert(self, word):
        node = self.root
        for ch in word:
            if ch not in node.children:
                node.children[ch] = TrieNode()
            node = node.children[ch]
        node.is_end = True

    def search(self, word):
        node = self._find(word)
        return node is not None and node.is_end

    def starts_with(self, prefix):
        return self._find(prefix) is not None

    def _find(self, prefix):
        node = self.root
        for ch in prefix:
            if ch not in node.children:
                return None
            node = node.children[ch]
        return node
```

**Step 2: Create Java templates**

`templates/java/BinarySearch.java`:
```java
public class BinarySearch {
    public static int binarySearch(int[] arr, int target) {
        int lo = 0, hi = arr.length - 1;
        while (lo <= hi) {
            int mid = lo + (hi - lo) / 2;
            if (arr[mid] == target) return mid;
            else if (arr[mid] < target) lo = mid + 1;
            else hi = mid - 1;
        }
        return -1;
    }
}
```

`templates/java/BFS.java`:
```java
import java.util.*;

public class BFS {
    public static Set<Integer> bfs(Map<Integer, List<Integer>> graph, int start) {
        Set<Integer> visited = new HashSet<>();
        Queue<Integer> queue = new LinkedList<>();
        visited.add(start);
        queue.add(start);
        while (!queue.isEmpty()) {
            int node = queue.poll();
            for (int neighbor : graph.getOrDefault(node, List.of())) {
                if (!visited.contains(neighbor)) {
                    visited.add(neighbor);
                    queue.add(neighbor);
                }
            }
        }
        return visited;
    }
}
```

`templates/java/DFS.java`:
```java
import java.util.*;

public class DFS {
    public static Set<Integer> dfsIterative(Map<Integer, List<Integer>> graph, int start) {
        Set<Integer> visited = new HashSet<>();
        Deque<Integer> stack = new ArrayDeque<>();
        stack.push(start);
        while (!stack.isEmpty()) {
            int node = stack.pop();
            if (visited.contains(node)) continue;
            visited.add(node);
            for (int neighbor : graph.getOrDefault(node, List.of())) {
                if (!visited.contains(neighbor)) {
                    stack.push(neighbor);
                }
            }
        }
        return visited;
    }
}
```

**Step 3: Verify** — confirm 6 Python files and 3 Java files exist.

**Step 4: Commit**

```bash
git add templates/
git commit -m "Add code templates for Python and Java"
```

---

### Task 5: Cheat Sheets

**Files:**
- Create: `templates/cheat-sheets/complexity-cheat-sheet.md`
- Create: `templates/cheat-sheets/python-builtins.md`
- Create: `templates/cheat-sheets/java-collections.md`
- Create: `templates/cheat-sheets/system-design-checklist.md`

**Step 1: Create `complexity-cheat-sheet.md`**

```markdown
# Time & Space Complexity Cheat Sheet

## Data Structures

| Structure | Access | Search | Insert | Delete | Space |
|-----------|--------|--------|--------|--------|-------|
| Array | O(1) | O(n) | O(n) | O(n) | O(n) |
| Linked List | O(n) | O(n) | O(1) | O(1) | O(n) |
| Hash Map | - | O(1) avg | O(1) avg | O(1) avg | O(n) |
| BST (balanced) | O(log n) | O(log n) | O(log n) | O(log n) | O(n) |
| Heap | - | O(n) | O(log n) | O(log n) | O(n) |
| Trie | - | O(m) | O(m) | O(m) | O(n*m) |

## Sorting Algorithms

| Algorithm | Best | Average | Worst | Space | Stable |
|-----------|------|---------|-------|-------|--------|
| Quicksort | O(n log n) | O(n log n) | O(n²) | O(log n) | No |
| Mergesort | O(n log n) | O(n log n) | O(n log n) | O(n) | Yes |
| Heapsort | O(n log n) | O(n log n) | O(n log n) | O(1) | No |
| Timsort | O(n) | O(n log n) | O(n log n) | O(n) | Yes |
| Counting Sort | O(n+k) | O(n+k) | O(n+k) | O(k) | Yes |

## Common Complexities (fastest to slowest)

O(1) < O(log n) < O(n) < O(n log n) < O(n²) < O(2ⁿ) < O(n!)
```

**Step 2: Create `python-builtins.md`**

```markdown
# Python Builtins for Interviews

## Collections

```python
from collections import defaultdict, Counter, deque, OrderedDict
from heapq import heappush, heappop, heapify
from bisect import bisect_left, bisect_right
from itertools import permutations, combinations, product
from functools import lru_cache
```

## Common Operations

```python
# Sorting
sorted(arr, key=lambda x: x[1], reverse=True)

# Heap (min-heap by default)
heapq.heappush(heap, val)
heapq.heappop(heap)
heapq.nlargest(k, arr)

# Counter
Counter("aabbc")  # {'a': 2, 'b': 2, 'c': 1}
counter.most_common(k)

# defaultdict
graph = defaultdict(list)
graph[u].append(v)

# deque
dq = deque([1, 2, 3])
dq.appendleft(0)
dq.pop()
dq.popleft()

# bisect (binary search on sorted list)
bisect_left(arr, target)   # leftmost insertion point
bisect_right(arr, target)  # rightmost insertion point

# String
"".join(chars)
s.split(), s.strip()
s.isalnum(), s.isdigit(), s.isalpha()
ord('a')  # 97, chr(97)  # 'a'

# Math
float('inf'), float('-inf')
divmod(a, b)  # (quotient, remainder)
abs(), min(), max(), sum()
pow(base, exp, mod)
```
```

**Step 3: Create `java-collections.md`**

```markdown
# Java Collections for Interviews

## Key Imports

```java
import java.util.*;
```

## Data Structures

```java
// Dynamic Array
List<Integer> list = new ArrayList<>();

// Linked List
LinkedList<Integer> ll = new LinkedList<>();

// Stack
Deque<Integer> stack = new ArrayDeque<>();
stack.push(1); stack.pop(); stack.peek();

// Queue
Queue<Integer> queue = new LinkedList<>();
queue.offer(1); queue.poll(); queue.peek();

// Min Heap
PriorityQueue<Integer> minHeap = new PriorityQueue<>();
// Max Heap
PriorityQueue<Integer> maxHeap = new PriorityQueue<>(Collections.reverseOrder());

// HashMap
Map<String, Integer> map = new HashMap<>();
map.getOrDefault(key, 0);
map.putIfAbsent(key, value);

// TreeMap (sorted)
TreeMap<Integer, String> treeMap = new TreeMap<>();
treeMap.firstKey(); treeMap.lastKey();
treeMap.floorKey(k); treeMap.ceilingKey(k);

// HashSet
Set<Integer> set = new HashSet<>();

// TreeSet (sorted)
TreeSet<Integer> treeSet = new TreeSet<>();
treeSet.floor(x); treeSet.ceiling(x);
```

## Common Patterns

```java
// Sort with comparator
Arrays.sort(arr, (a, b) -> a[0] - b[0]);
Collections.sort(list, Comparator.comparingInt(a -> a[1]));

// String <-> char[]
char[] chars = s.toCharArray();
String s = new String(chars);
String s = String.valueOf(chars);

// StringBuilder
StringBuilder sb = new StringBuilder();
sb.append("x"); sb.toString();

// Math
Math.max(), Math.min(), Math.abs()
Integer.MAX_VALUE, Integer.MIN_VALUE
```
```

**Step 4: Create `system-design-checklist.md`**

```markdown
# System Design Interview Checklist

## Step 1: Requirements (3-5 min)

- [ ] Clarify functional requirements (what does it do?)
- [ ] Clarify non-functional requirements (scale, latency, availability)
- [ ] Identify core features vs nice-to-haves
- [ ] Establish scale: users, requests/sec, data volume

## Step 2: High-Level Design (5-10 min)

- [ ] Draw main components (clients, servers, databases, caches)
- [ ] Define APIs for core features
- [ ] Choose communication patterns (REST, gRPC, WebSocket)
- [ ] Identify data flow

## Step 3: Data Model (5 min)

- [ ] Define key entities and relationships
- [ ] Choose SQL vs NoSQL with justification
- [ ] Design schema / document structure
- [ ] Plan indexing strategy

## Step 4: Deep Dive (10-15 min)

- [ ] Address bottlenecks and scaling
- [ ] Caching strategy (what, where, invalidation)
- [ ] Database sharding / partitioning if needed
- [ ] Load balancing approach
- [ ] CDN for static content if applicable
- [ ] Message queues for async processing

## Step 5: Address Trade-offs (5 min)

- [ ] Consistency vs availability (CAP theorem)
- [ ] Latency vs throughput
- [ ] Cost vs performance
- [ ] Complexity vs maintainability

## Common Numbers to Know

| Metric | Value |
|--------|-------|
| L1 cache ref | 0.5 ns |
| RAM ref | 100 ns |
| SSD read (4KB) | 150 μs |
| HDD seek | 10 ms |
| Round trip same datacenter | 0.5 ms |
| Round trip cross-continent | 150 ms |
```

**Step 5: Verify** — confirm all 4 cheat sheet files exist.

**Step 6: Commit**

```bash
git add templates/cheat-sheets/
git commit -m "Add cheat sheets for complexity, Python, Java, system design"
```

---

### Task 6: Company Prep Starters

**Files:**
- Create: `companies/google/notes.md`
- Create: `companies/google/problems/.gitkeep`
- Create: `companies/amazon/notes.md`
- Create: `companies/amazon/problems/.gitkeep`
- Create: `companies/amazon/behavioral/.gitkeep`
- Create: `companies/meta/notes.md`
- Create: `companies/meta/problems/.gitkeep`

**Step 1: Create company directories with notes**

Each `notes.md` follows:

```markdown
# <Company> Interview Prep

## Interview Process

-

## What They Look For

-

## Tips

-

## Resources

-
```

For Amazon, add a Leadership Principles section to `notes.md`:

```markdown
## Leadership Principles to Prepare For

- Customer Obsession
- Ownership
- Bias for Action
- Dive Deep
- Deliver Results
- (prepare STAR stories for each)
```

**Step 2: Create `problems/.gitkeep` and (for Amazon) `behavioral/.gitkeep`**

**Step 3: Verify** — confirm 3 company directories with notes.

**Step 4: Commit**

```bash
git add companies/
git commit -m "Add starter company prep folders"
```

---

## Task Summary

| Task | Description | Dependencies |
|------|-------------|--------------|
| 1 | Root files (README, progress, gitignore) | None |
| 2 | Topic directories with starter notes | None |
| 3 | Patterns library | None |
| 4 | Code templates (Python + Java) | None |
| 5 | Cheat sheets | None |
| 6 | Company prep starters | None |

All tasks are independent and can be executed in parallel.
