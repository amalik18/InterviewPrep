# Databricks Software Engineer — Senior/Staff Interview Study Guide

---

## Table of Contents

- [SECTION 0: Role Overview & Staff Expectations](#section-0-role-overview--staff-expectations)
- [SECTION 1: Interview Process](#section-1-interview-process)
- [SECTION 2: DSA Coding (Rounds 1 & 2)](#section-2-dsa-coding-rounds-1--2)
- [SECTION 3: Concurrency (Round 3)](#section-3-concurrency-round-3)
- [SECTION 4: System Design](#section-4-system-design)
- [SECTION 5: Databricks Domain Knowledge](#section-5-databricks-domain-knowledge)
- [SECTION 6: AI Platform Specifics](#section-6-ai-platform-specifics)
- [SECTION 7: Staff-Level Engineering](#section-7-staff-level-engineering)
- [SECTION 8: Coding Implementations with Tests](#section-8-coding-implementations-with-tests)
- [SECTION 9: Spark/Delta Hands-On Labs](#section-9-sparkdelta-hands-on-labs)
- [SECTION 10: Behavioral](#section-10-behavioral)
- [SECTION 11: Study Plans & Resources](#section-11-study-plans--resources)

---

# SECTION 0: ROLE OVERVIEW & STAFF EXPECTATIONS

## What "Staff Backend Engineer" Means (Competency Model)

A Staff Backend Engineer is evaluated on **scope**, **impact**, **leverage**, and **technical judgment** — not just implementation quality.

### Expected scope and impact
- **Owns** a complex backend domain end-to-end (e.g., job scheduling, cluster lifecycle, metadata services, permissions, billing/usage, query routing, eventing).
- Designs systems that support:
  - **Massive scale** (tenants, workspaces, clusters, jobs, artifacts)
  - **High reliability** (SLOs, graceful degradation, safe rollout)
  - **Strong security** (IAM integration, auditability, compliance)
  - **Cost efficiency** (compute, storage, network egress)
- Leads initiatives spanning multiple teams: writes design docs, aligns stakeholders, and drives execution.

### What interviews tend to probe at Staff level
- **Distributed systems fundamentals** applied to real services
- **Data consistency** and transactional boundaries
- **Performance engineering** and correctness under concurrency
- **Operational excellence**: SLOs, incident response, observability
- **Architecture & trade-offs**: what you chose and why
- **Leadership**: influence without authority, mentoring, roadmap shaping

## High-Probability Domains for Databricks Backend Roles

Even without the exact text, Databricks backend roles commonly touch some of:

### A. Control plane services
- Workspace metadata & APIs
- Cluster manager (provisioning, autoscaling, termination)
- Job scheduler / orchestration
- Secrets, tokens, auth, IAM integration
- Usage metering, billing attribution
- Feature flags, rollout systems, tenancy

### B. Data plane adjacent services
- Query routing / load balancing for SQL warehouses
- Data access services (credentials passthrough, short-lived creds)
- Storage-layer interactions (S3/ADLS/GCS), caching layers

### C. Lakehouse ecosystem knowledge (useful even for "backend")
- Apache Spark execution model
- Delta Lake transaction log semantics
- Unity Catalog concepts (permissions, audit)

## AI Platform Role Details

### Role DNA (Software Engineer, AI Platform)
- **Team**: Mosaic AI — Databricks' fastest-growing business
- **What you build**: MLflow, AI Gateway, Databricks Apps, Agent Framework, Agent Bricks, Foundation Model APIs
- **Languages**: Scala, Go, or Python (Scala is the primary Databricks backend language)
- **Focus**: Backend/infrastructure for AI workloads — reliability, latency, efficiency of distributed AI systems

### What This Role Actually Does Day-to-Day
You're building the **serving and orchestration infrastructure** that thousands of enterprises use to deploy AI. This is NOT training models — it's building the platform that makes AI deployment reliable, fast, and scalable. Think: "How do we serve 10,000 concurrent model inference requests with p99 < 100ms?" and "How do we route requests across multiple LLM providers with failover, rate limiting, and cost optimization?"

### Staff-level expectations in this domain
You are evaluated on your ability to:
- Design & ship **multi-tenant distributed services** with clear SLOs.
- Improve **reliability, latency, and efficiency** of distributed workloads.
- Make systems safe under **retries**: idempotency, deduplication, state machines.
- Own operational excellence: dashboards, alerting, incident prevention, rollout/backout.
- Influence across teams with design docs and crisp interfaces.

## Staff-Level Mindset Shift

You must signal:

Instead of:

> "Here's how I'd implement it."

Say:

> "At this scale, the bottleneck becomes metadata coordination. I'd isolate that behind a strongly consistent service and shard by dataset ID to avoid hot partitions."

Instead of:

> "We can store it in Redis."

Say:

> "Redis works until memory pressure grows. For durability, I'd front it with an LSM-backed system."

Depth + foresight = Staff signal.

---

# SECTION 1: INTERVIEW PROCESS

## Full Pipeline (3-8 weeks)

| Round | Format | Duration | Pass Rate | Focus |
|-------|--------|----------|-----------|-------|
| **1. Recruiter Screen** | Phone/Video | 30 min | ~70% | Background, why Databricks, role alignment |
| **2. Online Assessment** | CodeSignal (proctored, webcam) | 70 min | ~30% | 4 problems: 2 easy/med + 2 med/hard |
| **3. Technical Phone Screen** | CoderPad (live coding) | 60 min | ~20% | 1-2 LeetCode med-hard with follow-ups |
| **4. Hiring Manager** | Video | 60 min | -- | Past projects deep-dive, behavioral, level mapping |
| **5. Virtual Onsite** | 4-5 rounds back-to-back | ~5 hrs | -- | See below |
| **6. References** | Async | -- | -- | 1 manager + 2 senior peers (weighted HEAVILY) |
| **7. Hiring Committee -> VP** | Internal | -- | -- | Holistic review, VP of Eng final say |

## Virtual Onsite Rounds

| Round | Time | What It Tests | Tools |
|-------|------|--------------|-------|
| **Coding 1: Algorithms** | 60 min | DSA: graphs, trees, DP, arrays. Med-hard with follow-ups. | CoderPad (runnable code) |
| **Coding 2: Algorithms** | 60 min | Different DSA topic. Progressive difficulty ramp. | CoderPad |
| **Coding 3: Concurrency** | 60 min | Thread safety, synchronization, concurrent data structures. Hardest round. | CoderPad |
| **System Design** | 60 min | Data-platform-centric. Both high-level arch AND low-level (write code). | Google Docs (unusual -- practice this) |
| **Cross-functional / Behavioral** | 60 min | STAR stories, collaboration, conflict, customer impact, leadership. | Video |

## What Makes Databricks Different From FAANG
- **Dedicated concurrency round** -- most companies don't have this
- **System design is data-centric** -- "design a transaction log" not "design Twitter"
- **Questions often aren't pure LeetCode** -- generic problems with follow-ups on modularity, crash recovery, production readiness
- **Two system design variants**: High-level (architecture) OR low-level (write pseudocode/runnable code like a CS class project)
- **References checked before committee** and VP of Engineering has final veto
- **~25% of candidates switch teams** post-onsite -- evaluated broadly, not just for one team
- **Google Docs for system design** -- practice diagramming in text, not Excalidraw

---

# SECTION 2: DSA CODING (Rounds 1 & 2)

## 2.1 Topic Frequency Analysis

Based on 140+ Glassdoor reports, candidate accounts, and cross-referenced interviewing.io data:

| Topic | Frequency | Typical Difficulty | Databricks-Specific Notes |
|-------|-----------|-------------------|--------------------------|
| **Graphs** | 5/5 | Med-Hard | BFS/DFS, shortest path, connected components, topological sort |
| **Binary Search** | 5/5 | Med | Databricks distinguishes itself by frequently integrating BS problems |
| **Arrays/Strings** | 4/5 | Med | Sliding window, two-pointer, prefix sums |
| **Hash Maps** | 4/5 | Med | Frequency counting, grouping, caching |
| **Trees** | 4/5 | Med-Hard | Traversals, BST, serialization, path finding |
| **Heaps/Priority Queues** | 3/5 | Med-Hard | Top-K, streaming median, merge K sorted |
| **Dynamic Programming** | 3/5 | Hard | Classic DP with progressive follow-ups (e.g., House Robber -> circular -> skip K) |
| **Design/Simulation** | 3/5 | Med-Hard | Implement data structures, game logic, versioned systems |
| **Intervals** | 2/5 | Med | Merge, insert, meeting rooms |
| **Bit Manipulation/Math** | 2/5 | Hard | IP/CIDR notation problems |

## 2.2 Graphs (HIGHEST PRIORITY)

### Pattern 1: Grid DFS -- Connected Components

```python
# Max Area of Island (LC 695) -- CONFIRMED Databricks question
def max_area_of_island(grid):
    rows, cols = len(grid), len(grid[0])
    visited = set()

    def dfs(r, c):
        if (r < 0 or r >= rows or c < 0 or c >= cols
            or (r, c) in visited or grid[r][c] == 0):
            return 0
        visited.add((r, c))
        return 1 + dfs(r+1,c) + dfs(r-1,c) + dfs(r,c+1) + dfs(r,c-1)

    return max((dfs(r,c) for r in range(rows) for c in range(cols)), default=0)

# FOLLOW-UP patterns they might ask:
# 1. "What if the grid doesn't fit in memory?" -> Process in chunks, track boundary cells
# 2. "What if islands can wrap around edges?" -> Modular arithmetic on coordinates
# 3. "Count distinct island shapes" -> Canonicalize DFS path as signature
```

### Pattern 2: Shortest Path -- Dijkstra / BFS

```python
# Weighted shortest path -- Dijkstra's Algorithm
# Network Delay Time (LC 743) -- high-value practice
import heapq
from collections import defaultdict

def network_delay_time(times, n, k):
    graph = defaultdict(list)
    for u, v, w in times:
        graph[u].append((v, w))

    dist = {k: 0}
    heap = [(0, k)]

    while heap:
        d, u = heapq.heappop(heap)
        if d > dist.get(u, float('inf')):
            continue
        for v, w in graph[u]:
            new_dist = d + w
            if new_dist < dist.get(v, float('inf')):
                dist[v] = new_dist
                heapq.heappush(heap, (new_dist, v))

    if len(dist) == n:
        return max(dist.values())
    return -1

# Cheapest Flights Within K Stops (LC 787) -- modified Dijkstra / BFS
def find_cheapest_price(n, flights, src, dst, k):
    graph = defaultdict(list)
    for u, v, w in flights:
        graph[u].append((v, w))

    # BFS with pruning: (cost, node, stops)
    heap = [(0, src, 0)]
    # Track best cost to reach (node, stops)
    best = {}

    while heap:
        cost, node, stops = heapq.heappop(heap)
        if node == dst:
            return cost
        if stops > k:
            continue
        if (node, stops) in best and best[(node, stops)] <= cost:
            continue
        best[(node, stops)] = cost

        for nei, w in graph[node]:
            heapq.heappush(heap, (cost + w, nei, stops + 1))

    return -1
```

### Pattern 3: Topological Sort -- Dependency Resolution

```python
# Course Schedule (LC 207) -- can you finish all courses?
# Course Schedule II (LC 210) -- return ordering
from collections import deque, defaultdict

def find_order(num_courses, prerequisites):
    graph = defaultdict(list)
    indegree = [0] * num_courses

    for course, prereq in prerequisites:
        graph[prereq].append(course)
        indegree[course] += 1

    queue = deque(i for i in range(num_courses) if indegree[i] == 0)
    order = []

    while queue:
        node = queue.popleft()
        order.append(node)
        for nei in graph[node]:
            indegree[nei] -= 1
            if indegree[nei] == 0:
                queue.append(nei)

    return order if len(order) == num_courses else []

# FOLLOW-UP: "What if courses have weights and you want shortest total time?"
# -> Topological order + DP for longest path in DAG
```

### Pattern 4: Union-Find (Disjoint Set Union)

```python
class UnionFind:
    def __init__(self, n):
        self.parent = list(range(n))
        self.rank = [0] * n
        self.components = n

    def find(self, x):
        while self.parent[x] != x:
            self.parent[x] = self.parent[self.parent[x]]  # path halving
            x = self.parent[x]
        return x

    def union(self, x, y):
        px, py = self.find(x), self.find(y)
        if px == py:
            return False
        if self.rank[px] < self.rank[py]:
            px, py = py, px
        self.parent[py] = px
        if self.rank[px] == self.rank[py]:
            self.rank[px] += 1
        self.components -= 1
        return True

# Applications:
# - Number of Connected Components (LC 323)
# - Redundant Connection (LC 684) -- find edge creating cycle
# - Accounts Merge (LC 721) -- group emails by person
# - Graph Valid Tree (LC 261) -- n-1 edges + all connected
```

## 2.3 Binary Search (Databricks Favorite)

Databricks asks BS problems at an unusually high rate. Master all patterns:

```python
# Pattern 1: Standard -- find target in sorted array
def binary_search(nums, target):
    lo, hi = 0, len(nums) - 1
    while lo <= hi:
        mid = (lo + hi) // 2
        if nums[mid] == target: return mid
        elif nums[mid] < target: lo = mid + 1
        else: hi = mid - 1
    return -1

# Pattern 2: Search in Rotated Sorted Array (LC 33)
def search_rotated(nums, target):
    lo, hi = 0, len(nums) - 1
    while lo <= hi:
        mid = (lo + hi) // 2
        if nums[mid] == target:
            return mid
        # Determine which half is sorted
        if nums[lo] <= nums[mid]:  # left is sorted
            if nums[lo] <= target < nums[mid]:
                hi = mid - 1
            else:
                lo = mid + 1
        else:  # right is sorted
            if nums[mid] < target <= nums[hi]:
                lo = mid + 1
            else:
                hi = mid - 1
    return -1

# Pattern 3: Binary Search on Answer (VERY COMMON at Databricks)
# "What is the minimum X such that some condition holds?"
# Capacity to Ship Packages (LC 1011)
def ship_within_days(weights, days):
    lo, hi = max(weights), sum(weights)

    def can_ship(capacity):
        d, curr = 1, 0
        for w in weights:
            if curr + w > capacity:
                d += 1
                curr = 0
            curr += w
        return d <= days

    while lo < hi:
        mid = (lo + hi) // 2
        if can_ship(mid):
            hi = mid
        else:
            lo = mid + 1
    return lo

# Pattern 4: Find boundary (first True, last False)
def first_true(lo, hi, predicate):
    while lo < hi:
        mid = (lo + hi) // 2
        if predicate(mid):
            hi = mid
        else:
            lo = mid + 1
    return lo

# More BS problems to practice: LC 34, 74, 153, 162, 240, 410, 875, 1482
```

## 2.4 Dynamic Programming

```python
# House Robber (LC 198) -- CONFIRMED Databricks question
def rob(nums):
    prev2, prev1 = 0, 0
    for n in nums:
        prev2, prev1 = prev1, max(prev1, prev2 + n)
    return prev1

# House Robber II -- circular (LC 213) -- CONFIRMED follow-up
def rob_circular(nums):
    if len(nums) == 1: return nums[0]
    return max(rob(nums[1:]), rob(nums[:-1]))

# House Robber III -- tree (LC 337) -- possible follow-up
def rob_tree(root):
    def dfs(node):
        if not node: return (0, 0)  # (rob_this, skip_this)
        left = dfs(node.left)
        right = dfs(node.right)
        rob_this = node.val + left[1] + right[1]
        skip_this = max(left) + max(right)
        return (rob_this, skip_this)
    return max(dfs(root))

# Longest Increasing Subsequence (LC 300) -- O(n log n) with BS
from bisect import bisect_left
def length_of_lis(nums):
    tails = []
    for x in nums:
        pos = bisect_left(tails, x)
        if pos == len(tails):
            tails.append(x)
        else:
            tails[pos] = x
    return len(tails)

# Edit Distance (LC 72) -- tests 2D DP fundamentals
def min_distance(word1, word2):
    m, n = len(word1), len(word2)
    dp = [[0] * (n + 1) for _ in range(m + 1)]
    for i in range(m + 1): dp[i][0] = i
    for j in range(n + 1): dp[0][j] = j
    for i in range(1, m + 1):
        for j in range(1, n + 1):
            if word1[i-1] == word2[j-1]:
                dp[i][j] = dp[i-1][j-1]
            else:
                dp[i][j] = 1 + min(dp[i-1][j], dp[i][j-1], dp[i-1][j-1])
    return dp[m][n]

# Coin Change (LC 322) -- classic unbounded knapsack
def coin_change(coins, amount):
    dp = [float('inf')] * (amount + 1)
    dp[0] = 0
    for c in coins:
        for a in range(c, amount + 1):
            dp[a] = min(dp[a], dp[a - c] + 1)
    return dp[amount] if dp[amount] != float('inf') else -1
```

## 2.5 Sliding Window / Two Pointer

```python
# Find All Anagrams (LC 438) -- CONFIRMED Databricks
from collections import Counter
def find_anagrams(s, p):
    if len(p) > len(s): return []
    p_count = Counter(p)
    s_count = Counter(s[:len(p)])
    result = [0] if s_count == p_count else []
    for i in range(len(p), len(s)):
        s_count[s[i]] += 1
        left = s[i - len(p)]
        s_count[left] -= 1
        if s_count[left] == 0: del s_count[left]
        if s_count == p_count: result.append(i - len(p) + 1)
    return result

# Minimum Window Substring (LC 76) -- hard but important
def min_window(s, t):
    need = Counter(t)
    missing = len(t)
    left = start = end = 0
    for right, c in enumerate(s, 1):
        missing -= need[c] > 0
        need[c] -= 1
        if not missing:
            while left < right and need[s[left]] < 0:
                need[s[left]] += 1
                left += 1
            if not end or right - left <= end - start:
                start, end = left, right
            need[s[left]] += 1
            missing += 1
            left += 1
    return s[start:end]

# Longest Substring Without Repeating (LC 3)
def length_of_longest_substring(s):
    seen = {}
    left = max_len = 0
    for right, c in enumerate(s):
        if c in seen and seen[c] >= left:
            left = seen[c] + 1
        seen[c] = right
        max_len = max(max_len, right - left + 1)
    return max_len
```

## 2.6 Design/Simulation Problems (Databricks-Specific Style)

These aren't pure LeetCode -- they're closer to what Databricks actually builds.

```python
# Time-Based Key-Value Store (LC 981) -- CONFIRMED
from collections import defaultdict
import bisect

class TimeMap:
    def __init__(self):
        self.store = defaultdict(list)

    def set(self, key, value, timestamp):
        self.store[key].append((timestamp, value))

    def get(self, key, timestamp):
        if key not in self.store: return ""
        vals = self.store[key]
        idx = bisect.bisect_right(vals, (timestamp, chr(127))) - 1
        return vals[idx][1] if idx >= 0 else ""

# Snapshot Array (LC 1146) -- CONFIRMED (versioned iterator)
class SnapshotArray:
    def __init__(self, length):
        self.data = [[(0, 0)] for _ in range(length)]
        self.snap_id = 0

    def set(self, index, val):
        self.data[index].append((self.snap_id, val))

    def snap(self):
        self.snap_id += 1
        return self.snap_id - 1

    def get(self, index, snap_id):
        arr = self.data[index]
        idx = bisect.bisect_right(arr, (snap_id, float('inf'))) - 1
        return arr[idx][1]

# Variable-sized Tic-Tac-Toe (LC 348) -- CONFIRMED
class TicTacToe:
    def __init__(self, n):
        self.n = n
        self.rows = [0]*n; self.cols = [0]*n
        self.diag = self.anti = 0

    def move(self, row, col, player):
        d = 1 if player == 1 else -1
        self.rows[row] += d; self.cols[col] += d
        if row == col: self.diag += d
        if row + col == self.n - 1: self.anti += d
        target = self.n * d
        if self.rows[row]==target or self.cols[col]==target \
           or self.diag==target or self.anti==target:
            return player
        return 0

# LRU Cache (LC 146) -- classic design, often basis for concurrency follow-up
from collections import OrderedDict

class LRUCache:
    def __init__(self, capacity):
        self.cap = capacity
        self.cache = OrderedDict()

    def get(self, key):
        if key not in self.cache: return -1
        self.cache.move_to_end(key)
        return self.cache[key]

    def put(self, key, value):
        if key in self.cache: self.cache.move_to_end(key)
        self.cache[key] = value
        if len(self.cache) > self.cap:
            self.cache.popitem(last=False)

# File System Path (reported: "given array of string commands, output correct path")
def simplify_path(path):
    stack = []
    for part in path.split('/'):
        if part == '..':
            if stack: stack.pop()
        elif part and part != '.':
            stack.append(part)
    return '/' + '/'.join(stack)

# Load Tracking (reported: "average put/get calls per second in last 5 minutes")
from collections import deque
import time

class LoadTracker:
    def __init__(self, window_seconds=300):
        self.window = window_seconds
        self.events = deque()  # (timestamp, event_type)

    def record(self, event_type):
        now = time.time()
        self.events.append((now, event_type))
        self._cleanup(now)

    def _cleanup(self, now):
        while self.events and self.events[0][0] < now - self.window:
            self.events.popleft()

    def avg_per_second(self, event_type=None):
        now = time.time()
        self._cleanup(now)
        count = sum(1 for _, t in self.events if event_type is None or t == event_type)
        return count / self.window
```

## 2.7 Coding Strategy for Databricks

**Step 1: Clarify** (1-2 min)
- "Can I assume the input fits in memory?"
- "Are there duplicates?" "Can values be negative?"
- "What should I return for empty input?"

**Step 2: Approach** (2-3 min)
- State the algorithm in words
- Give time/space complexity BEFORE coding
- "I'll start with O(n^2) brute force, then optimize to O(n log n) using..."

**Step 3: Code** (15-20 min)
- Write clean, modular code with helpers
- Use descriptive names (not `i, j` for everything)
- Handle edge cases inline with comments

**Step 4: Verify** (3-5 min)
- Trace through a small example
- Check: empty input, single element, all same values, very large input

**Step 5: Follow-ups** (5-15 min)
- Databricks LOVES progressive difficulty ramps
- Common patterns: "What if circular?" "What if streaming?" "What if we need crash recovery?" "What about thread safety?"

---

# SECTION 3: CONCURRENCY (Round 3)

This is where most candidates fail. It's a dedicated 60-minute round that tests your ability to write thread-safe, concurrent systems. Practice this as much as DSA.

## 3.1 Threading Primitives Reference

### Python threading Module
```python
import threading

# === LOCK (Mutex) ===
# Only one thread can hold it at a time
lock = threading.Lock()
lock.acquire()        # blocks until available
lock.release()        # must release from same thread
# Preferred: context manager
with lock:
    # critical section
    pass

# === RLOCK (Reentrant Lock) ===
# Same thread can acquire multiple times (must release same number)
rlock = threading.RLock()
with rlock:
    with rlock:  # OK! Same thread re-enters
        pass

# === CONDITION ===
# Wait/notify pattern -- always used with a lock
cond = threading.Condition()
# Waiting thread:
with cond:
    while not some_condition():
        cond.wait()          # atomically: release lock + sleep
    # condition is true, lock is re-acquired
# Signaling thread:
with cond:
    make_condition_true()
    cond.notify()            # wake ONE waiter
    cond.notify_all()        # wake ALL waiters

# === SEMAPHORE ===
# Allows N concurrent threads
sem = threading.Semaphore(3)
with sem:
    # at most 3 threads here concurrently
    pass

# === EVENT ===
# Simple boolean flag
event = threading.Event()
event.set()          # flag = True, wake all waiters
event.clear()        # flag = False
event.wait()         # block until flag is True
event.is_set()       # check without blocking

# === BARRIER ===
# N threads must all arrive before any proceed
barrier = threading.Barrier(3)
barrier.wait()       # blocks until 3 threads call wait()
```

### Java Concurrency (If You Interview in Java)
```java
// Key classes to know:
// synchronized, ReentrantLock, ReadWriteLock
// Condition (lock.newCondition())
// Semaphore, CountDownLatch, CyclicBarrier
// AtomicInteger, AtomicReference (CAS-based)
// ConcurrentHashMap, BlockingQueue, CopyOnWriteArrayList
// ExecutorService, Future, CompletableFuture
// ThreadLocal
```

## 3.2 Pattern: Producer-Consumer (Bounded Buffer)

This is the most fundamental concurrency pattern. Know it cold.

```python
import threading
from collections import deque

class BoundedBlockingQueue:
    """Thread-safe bounded queue with blocking put/get."""

    def __init__(self, capacity):
        self.capacity = capacity
        self.queue = deque()
        self.lock = threading.Lock()
        self.not_empty = threading.Condition(self.lock)
        self.not_full = threading.Condition(self.lock)

    def put(self, item):
        with self.not_full:
            while len(self.queue) >= self.capacity:
                self.not_full.wait()
            self.queue.append(item)
            self.not_empty.notify()

    def get(self):
        with self.not_empty:
            while len(self.queue) == 0:
                self.not_empty.wait()
            item = self.queue.popleft()
            self.not_full.notify()
            return item

    def size(self):
        with self.lock:
            return len(self.queue)

# === Testing with threads ===
import time

def producer(queue, items):
    for item in items:
        queue.put(item)
        print(f"Produced: {item}")
        time.sleep(0.1)

def consumer(queue, count):
    for _ in range(count):
        item = queue.get()
        print(f"Consumed: {item}")
        time.sleep(0.2)

q = BoundedBlockingQueue(5)
t1 = threading.Thread(target=producer, args=(q, range(20)))
t2 = threading.Thread(target=consumer, args=(q, 20))
t1.start(); t2.start()
t1.join(); t2.join()
```

## 3.3 Pattern: Readers-Writers Lock

```python
class ReadWriteLock:
    """Multiple readers OR single writer, no starvation."""

    def __init__(self):
        self.readers = 0
        self.resource_lock = threading.Lock()     # protects the shared resource
        self.readers_lock = threading.Lock()      # protects reader count
        self.service_queue = threading.Lock()     # prevents writer starvation

    def acquire_read(self):
        self.service_queue.acquire()
        self.service_queue.release()

        with self.readers_lock:
            self.readers += 1
            if self.readers == 1:
                self.resource_lock.acquire()      # first reader locks resource

    def release_read(self):
        with self.readers_lock:
            self.readers -= 1
            if self.readers == 0:
                self.resource_lock.release()      # last reader unlocks resource

    def acquire_write(self):
        self.service_queue.acquire()              # writer queues up
        self.resource_lock.acquire()              # exclusive access

    def release_write(self):
        self.resource_lock.release()
        self.service_queue.release()
```

## 3.4 Pattern: Concurrent Logger (CONFIRMED Databricks Question)

```python
import threading
import heapq

class OrderedConcurrentLogger:
    """
    Messages arrive concurrently with timestamps but may be out of order.
    Logger must output in timestamp order with bounded delay (watermark).

    This is directly analogous to how Spark Structured Streaming handles
    late-arriving events -- a concept Databricks interviewers care about.
    """

    def __init__(self, max_delay=5.0):
        self.buffer = []           # min-heap of (timestamp, seq, message)
        self.lock = threading.Lock()
        self.max_delay = max_delay
        self.watermark = 0.0       # all messages before this are flushed
        self.output = []           # ordered output
        self.seq = 0               # tiebreaker for equal timestamps

    def log(self, timestamp, message):
        """Thread-safe: any thread can call this concurrently."""
        with self.lock:
            if timestamp < self.watermark:
                # Late message -- drop or log warning
                return False
            heapq.heappush(self.buffer, (timestamp, self.seq, message))
            self.seq += 1
            self._flush(timestamp)
            return True

    def _flush(self, current_time):
        """Emit all messages older than (current_time - max_delay)."""
        new_watermark = current_time - self.max_delay
        while self.buffer and self.buffer[0][0] <= new_watermark:
            ts, _, msg = heapq.heappop(self.buffer)
            self.output.append((ts, msg))
        self.watermark = max(self.watermark, new_watermark)

    def flush_all(self):
        """Force flush everything (e.g., on shutdown)."""
        with self.lock:
            while self.buffer:
                ts, _, msg = heapq.heappop(self.buffer)
                self.output.append((ts, msg))

    def get_output(self):
        with self.lock:
            return list(self.output)

# FOLLOW-UPS the interviewer might ask:
# 1. "What if messages have the same timestamp?" -> Use sequence number as tiebreaker
# 2. "How do you handle backpressure?" -> Limit buffer size, block producers
# 3. "What if a thread crashes mid-log?" -> Lock is released by context manager
# 4. "How would you make this persistent?" -> WAL (write-ahead log) to disk
```

## 3.5 Pattern: Rate Limiter

```python
import threading
import time

class SlidingWindowRateLimiter:
    """Allow at most `max_requests` in any `window_seconds` period."""

    def __init__(self, max_requests, window_seconds):
        self.max_requests = max_requests
        self.window = window_seconds
        self.timestamps = []
        self.lock = threading.Lock()

    def allow(self):
        with self.lock:
            now = time.time()
            cutoff = now - self.window

            # Remove expired timestamps
            while self.timestamps and self.timestamps[0] < cutoff:
                self.timestamps.pop(0)  # O(n) -- use deque for O(1)

            if len(self.timestamps) < self.max_requests:
                self.timestamps.append(now)
                return True
            return False

class TokenBucketRateLimiter:
    """Smooth rate limiting with burst capacity."""

    def __init__(self, rate, capacity):
        self.rate = rate
        self.capacity = capacity
        self.tokens = capacity
        self.last_refill = time.time()
        self.lock = threading.Lock()

    def allow(self, tokens=1):
        with self.lock:
            now = time.time()
            self.tokens = min(
                self.capacity,
                self.tokens + (now - self.last_refill) * self.rate
            )
            self.last_refill = now
            if self.tokens >= tokens:
                self.tokens -= tokens
                return True
            return False
```

## 3.6 Pattern: Thread-Safe Data Structures

```python
# Thread-Safe LRU Cache (combines DSA + concurrency -- perfect Databricks question)
class ConcurrentLRUCache:
    def __init__(self, capacity):
        self.capacity = capacity
        self.cache = OrderedDict()
        self.lock = threading.RLock()  # RLock allows get() inside put()

    def get(self, key):
        with self.lock:
            if key not in self.cache:
                return -1
            self.cache.move_to_end(key)
            return self.cache[key]

    def put(self, key, value):
        with self.lock:
            if key in self.cache:
                self.cache.move_to_end(key)
            self.cache[key] = value
            if len(self.cache) > self.capacity:
                self.cache.popitem(last=False)

# Thread-Safe Counter (multiple approaches)
class AtomicCounter:
    """Approach 1: Lock-based"""
    def __init__(self):
        self.value = 0
        self.lock = threading.Lock()

    def increment(self):
        with self.lock:
            self.value += 1
            return self.value

# Approach 2: Lock-free with compare-and-swap (conceptual -- Python doesn't have CAS)
# In Java: AtomicInteger.incrementAndGet() uses hardware CAS
# In C++: std::atomic<int> with fetch_add
```

## 3.7 Classic Concurrency Problems (LeetCode)

```python
# Print in Order (LC 1114)
class Foo:
    def __init__(self):
        self.second_gate = threading.Event()
        self.third_gate = threading.Event()

    def first(self, printFirst):
        printFirst()
        self.second_gate.set()

    def second(self, printSecond):
        self.second_gate.wait()
        printSecond()
        self.third_gate.set()

    def third(self, printThird):
        self.third_gate.wait()
        printThird()

# Print FooBar Alternately (LC 1115)
class FooBar:
    def __init__(self, n):
        self.n = n
        self.foo_gate = threading.Event()
        self.bar_gate = threading.Event()
        self.foo_gate.set()  # foo goes first

    def foo(self, printFoo):
        for _ in range(self.n):
            self.foo_gate.wait()
            self.foo_gate.clear()
            printFoo()
            self.bar_gate.set()

    def bar(self, printBar):
        for _ in range(self.n):
            self.bar_gate.wait()
            self.bar_gate.clear()
            printBar()
            self.foo_gate.set()

# Building H2O (LC 1117)
class H2O:
    def __init__(self):
        self.h_sem = threading.Semaphore(2)
        self.o_sem = threading.Semaphore(0)
        self.barrier = threading.Barrier(3)
        self.lock = threading.Lock()
        self.h_count = 0

    def hydrogen(self, releaseHydrogen):
        self.h_sem.acquire()
        releaseHydrogen()
        with self.lock:
            self.h_count += 1
            if self.h_count == 2:
                self.o_sem.release()
                self.h_count = 0
        self.barrier.wait()
        self.h_sem.release()

    def oxygen(self, releaseOxygen):
        self.o_sem.acquire()
        releaseOxygen()
        self.barrier.wait()

# Dining Philosophers (LC 1226) -- deadlock prevention
class DiningPhilosophers:
    def __init__(self):
        self.forks = [threading.Lock() for _ in range(5)]

    def wantsToEat(self, philosopher, *actions):
        # Prevent deadlock: always pick up lower-numbered fork first
        first = min(philosopher, (philosopher + 1) % 5)
        second = max(philosopher, (philosopher + 1) % 5)

        with self.forks[first]:
            with self.forks[second]:
                for action in actions:
                    action()
```

## 3.8 Concurrency for AI Serving: Batching Inference Server

AI serving is inherently concurrent. The concurrency round may be directly relevant:

```python
# Scenario: Implement a batching inference server
# Requests arrive individually but must be batched for GPU efficiency

import threading
import time
from collections import deque

class BatchingInferenceServer:
    """
    Collects individual requests and batches them for GPU inference.
    Flushes when batch is full OR timeout expires (whichever comes first).
    """

    def __init__(self, model, max_batch_size=32, max_wait_ms=50):
        self.model = model
        self.max_batch = max_batch_size
        self.max_wait = max_wait_ms / 1000.0
        self.queue = deque()          # (input, future_result)
        self.lock = threading.Lock()
        self.batch_ready = threading.Condition(self.lock)
        self.worker = threading.Thread(target=self._batch_loop, daemon=True)
        self.worker.start()

    def predict(self, input_data):
        """Called by request handler thread. Blocks until result is ready."""
        result_event = threading.Event()
        result_holder = [None]

        with self.lock:
            self.queue.append((input_data, result_event, result_holder))
            if len(self.queue) >= self.max_batch:
                self.batch_ready.notify()

        result_event.wait()  # block until batch is processed
        return result_holder[0]

    def _batch_loop(self):
        """Background thread that collects and processes batches."""
        while True:
            batch = []
            with self.lock:
                # Wait for batch to fill or timeout
                deadline = time.time() + self.max_wait
                while len(self.queue) < self.max_batch:
                    remaining = deadline - time.time()
                    if remaining <= 0:
                        break
                    self.batch_ready.wait(timeout=remaining)

                # Collect batch
                while self.queue and len(batch) < self.max_batch:
                    batch.append(self.queue.popleft())

            if not batch:
                continue

            # Process batch on GPU (outside lock!)
            inputs = [item[0] for item in batch]
            outputs = self.model.batch_predict(inputs)  # GPU inference

            # Deliver results
            for (_, event, holder), output in zip(batch, outputs):
                holder[0] = output
                event.set()
```

## 3.9 Concurrency Concepts Checklist

You MUST be able to explain these if asked:

- [ ] **Deadlock**: 4 conditions (mutual exclusion, hold-and-wait, no preemption, circular wait). Prevention strategies (lock ordering, timeout, tryLock).
- [ ] **Race condition**: Two threads access shared state, at least one writes, no synchronization. Fix with locks or atomic operations.
- [ ] **Livelock**: Threads keep responding to each other but make no progress (unlike deadlock where they're stuck).
- [ ] **Starvation**: A thread never gets resources (e.g., writer starvation in reader-writer problem).
- [ ] **Priority inversion**: Low-priority thread holds lock needed by high-priority thread.
- [ ] **Happens-before relationship**: Ordering guarantee for memory visibility.
- [ ] **Volatile / memory barriers**: Ensure writes by one thread are visible to others.
- [ ] **CAS (Compare-And-Swap)**: Atomic hardware instruction for lock-free algorithms.
- [ ] **Thread pool sizing**: CPU-bound = num_cores. I/O-bound = num_cores * (1 + wait_time/compute_time).
- [ ] **Futures/Promises**: `concurrent.futures.ThreadPoolExecutor`, `asyncio`, `CompletableFuture`.

---

# SECTION 4: SYSTEM DESIGN

## 4.1 Databricks-Flavored System Design Framework

### Step 1: Requirements & Scope (3-5 min)
Ask clarifying questions. Databricks interviewers expect you to think about:
- **Data characteristics**: Structured vs semi-structured? Append-only vs mutable? Volume?
- **Consistency model**: Strong consistency? Eventual? Snapshot isolation?
- **Latency**: Real-time (<1s), near-real-time (<1min), batch (hours)?
- **Multi-tenancy**: Single user or thousands of concurrent users?
- **Fault tolerance**: What happens when a node dies mid-operation?

### Step 2: High-Level Design (5-10 min)
Draw major components. Label arrows with protocols (REST, gRPC, Kafka, JDBC).

### Step 3: Deep Dive (20-30 min)
Interviewer picks 1-2 areas. Go deep on data structures, algorithms, concurrency, failure modes.

### Step 4: Trade-offs & Scaling (5-10 min)
What are bottlenecks? How to scale 10x/100x? What if requirements change?

### Staff-Level System Design Approach
When given a prompt, explicitly walk through:

1. **Requirements**
   - Functional requirements (FR)
   - Non-functional requirements (NFR): SLOs, scale, security, compliance
2. **Core entities and flows**
3. **Data model + consistency needs**
4. **Architecture**
   - Sync vs async boundaries
   - Stateless services, stateful stores
5. **Failure modes**
   - Retries, idempotency, deduplication
6. **Observability**
   - Metrics, traces, logs, audit
7. **Rollout + migration strategy**
8. **Cost considerations**
9. **Security model**
10. **Open questions / risks**

This structure is itself a Staff signal.

## 4.2 Design 1: Transaction Log (Delta Lake `_delta_log`)

**Requirements**: Ordered append-only log that enables ACID transactions on cloud object storage. Support concurrent readers and writers. Provide snapshot isolation.

**Data model**:
```
_delta_log/
|-- 00000000000000000000.json   <- version 0
|-- 00000000000000000001.json   <- version 1
|-- ...
|-- 00000000000000000010.checkpoint.parquet  <- checkpoint at version 10
|-- 00000000000000000011.json
|-- _last_checkpoint              <- pointer to latest checkpoint
```

Each version file contains **actions**:
```json
{"add": {"path": "part-001.parquet", "size": 1048576, "stats": {...}}}
{"remove": {"path": "part-000.parquet", "timestamp": 1706745600000}}
{"metaData": {"schemaString": "...", "partitionColumns": [...]}}
{"commitInfo": {"operation": "MERGE", "operationParameters": {...}}}
```

**Read path** (how to reconstruct table state):
1. Find latest checkpoint from `_last_checkpoint`
2. Read checkpoint Parquet (contains snapshot of all active files)
3. Read all JSON logs after checkpoint version
4. Apply add/remove actions -> get current set of active files
5. Read those Parquet files = table data

**Write path** (optimistic concurrency):
1. Read current table version (N)
2. Compute changes (new files to add, old files to remove)
3. Attempt to write `N+1.json` atomically
4. Cloud object stores have atomic PUT-if-absent: if `N+1.json` already exists -> conflict
5. On conflict: re-read log, check if changes conflict (e.g., both modified same partition)
6. If no conflict: rebase and retry. If conflict: abort or merge.

**Checkpointing**:
- Every K commits (default 10), write a checkpoint Parquet file
- Contains complete snapshot: all active files, table metadata, schema
- Speeds up reads (don't need to replay entire log history)

**Scaling considerations**:
- Thousands of small JSON files -> checkpoint compaction
- Large tables with millions of files -> partition-level statistics in log for pruning
- Multi-cluster concurrent writes -> optimistic concurrency + conflict detection

## 4.3 Design 2: Distributed Query Engine (Spark SQL)

**Requirements**: Execute SQL queries across terabytes of data stored in cloud object storage. Support joins, aggregations, sorts. Handle thousands of concurrent queries.

**Architecture**:
```
User Query (SQL / DataFrame API)
    |
    v
+----------------------+
| Driver               |
| |-- Parser (SQL->AST)|
| |-- Analyzer         | <- Catalog (Unity Catalog) for schema resolution
| |-- Optimizer        | <- Catalyst: predicate pushdown, join reorder, etc.
| |-- Planner          | <- Choose join strategies, determine shuffle boundaries
| |-- Code Gen         | <- Whole-stage codegen / Photon native code
| |-- DAG Scheduler    | <- Split into stages at shuffle boundaries
| |-- Task Scheduler   | <- Assign tasks to executors (data locality)
|                      |
+----------------------+
| Cluster Manager      | <- YARN / K8s / Databricks serverless
+----------------------+
    |
    |-- Executor 1: [Task1] [Task2] ... <- Each task processes one partition
    |-- Executor 2: [Task3] [Task4] ...
    |-- Executor N: ...
```

**Join strategies** (key depth area):
| Strategy | When | Cost |
|----------|------|------|
| Broadcast Hash | One side < broadcast threshold (10MB default) | O(n) scan, no shuffle |
| Sort-Merge | Both sides large, keys sortable | O(n log n) sort + O(n) merge, requires shuffle |
| Shuffle Hash | One side somewhat smaller | O(n) hash + O(m) probe, requires shuffle |
| Bucket | Pre-bucketed on join key | No shuffle at join time (shuffle happened at write time) |

**Adaptive Query Execution (AQE)** -- runtime re-optimization:
- After each stage completes, check actual partition sizes
- **Auto-coalesce**: Merge small shuffle partitions -> reduce task overhead
- **Skew join**: Split large partitions, replicate small-side data
- **Join conversion**: Switch sort-merge -> broadcast if runtime stats show one side is small

**Fault tolerance**:
- Task failure -> retry on same or different executor (lineage-based recomputation)
- Executor failure -> reschedule all its tasks to other executors
- Driver failure -> job fails (single point of failure -- mitigated by driver HA in Databricks)

## 4.4 Design 3: Distributed File System (Reported Question)

**Requirements**: Store and retrieve files across a cluster. Handle billions of small to large files. Support concurrent reads and writes.

**Architecture** (HDFS-inspired):
```
Client
  |
  v
NameNode (metadata)     <->     DataNode 1
  |                             DataNode 2
  |                             DataNode 3
  |                             ...
  |-- Block mapping: file -> [block_id -> {DN1, DN2, DN3}]
```

**Key design decisions**:
- **Block size**: 128MB (optimized for throughput on HDDs/SSDs)
- **Replication factor**: 3 (rack-aware placement for fault tolerance)
- **NameNode**: Single metadata server (HA with standby + shared edit log)
- **Write path**: Client -> NameNode (allocate blocks) -> pipeline write to 3 DataNodes
- **Read path**: Client -> NameNode (get block locations) -> read from nearest DataNode
- **Consistency**: Write-once-read-many (HDFS) or read-after-write (cloud object stores)

## 4.5 Design 4: Distributed Lakehouse Query Engine (Mock Walkthrough)

### Prompt
Design a simplified version of a query engine similar to what runs on top of **Apache Spark** with storage similar to **Delta Lake**.

### Phase 1 -- Clarification (What a Staff Engineer Does First)

You should ask:
- OLTP or OLAP?
- Batch only or streaming too?
- SQL only?
- Data size? (TB? PB? EB?)
- Multi-tenant?
- Latency target?
- Cloud object storage backend?

Assume:
- OLAP
- Petabyte scale
- SQL interface
- Cloud object storage (like S3)
- Multi-tenant
- Interactive latency (seconds)

### Phase 2 -- High-Level Architecture

#### Components
1. Query Gateway (API + Auth)
2. SQL Parser
3. Logical Planner
4. Cost-Based Optimizer
5. Physical Planner
6. Execution Coordinator
7. Worker Nodes
8. Metadata Service
9. Storage Layer (object store)

#### Staff-Level Insight #1:
> The real bottleneck is metadata and shuffle coordination, not compute.

Highlight:
- Metadata consistency
- Partition pruning
- Statistics tracking
- Shuffle amplification

### Phase 3 -- Storage Design

Use:
- Columnar storage (e.g., Parquet)
- Partitioned by high-cardinality column carefully
- Metadata log for ACID

Discuss:
- Snapshot isolation
- Transaction log compaction
- Small file problem
- Z-order clustering

Staff signal:
> Object storage is slow for listing; we must avoid directory scans via metadata indexing.

### Phase 4 -- Query Execution

Explain:
- Lazy DAG construction
- Stage breakdown by shuffle boundaries
- Pushdown filters
- Vectorized execution
- Codegen

#### Staff-Level Signal: Skew Mitigation

Mention:
- Adaptive query execution
- Salting skewed keys
- Dynamic partition sizing
- Broadcast joins vs shuffle joins

### Phase 5 -- Multi-Tenancy

Key points:
- Workload isolation
- Resource quotas
- Admission control
- Fair scheduling
- Noisy neighbor protection

Staff-level discussion:
> Do we isolate at cluster level or enforce via resource groups?

### Phase 6 -- Failure Handling

- Worker failure -> re-execute task
- Driver failure -> restart with lineage DAG
- Metadata corruption -> snapshot rollback
- Network partition -> quorum-based commit

### Phase 7 -- Tradeoffs

| Decision           | Tradeoff                                   |
| ------------------ | ------------------------------------------ |
| Columnar           | Great for analytics, poor for point lookup |
| Object storage     | Cheap, high latency                        |
| Broadcast join     | Memory heavy                               |
| Strong consistency | Lower throughput                           |

This structured depth is what signals Staff.

## 4.6 Design 5: Job Scheduler for Multi-tenant Platform

### FR
- Users define jobs with schedules (cron), dependencies, retries
- Run history, status, logs, cancellation
- Concurrency limits per workspace

### NFR
- Scale: millions of jobs, high churn of runs
- Correctness: avoid duplicate runs (or define semantics)
- Availability: scheduler should degrade gracefully
- Latency: start runs within e.g. 1-2 minutes of schedule
- Multi-tenant fairness and quotas

### Architecture (reference)
- **API service**: CRUD jobs
- **Scheduler service**:
  - Determines "due" triggers
  - Enqueues RunRequests
- **Queue** (Kafka/SQS/PubSub)
- **Run Controller service**:
  - Creates a run record
  - Drives lifecycle (start -> running -> terminal)
- **Worker/Executor layer**:
  - Submits compute (clusters/warehouses)
- **State store**:
  - Jobs table
  - Runs table (partitioned by workspace, time)
  - Dedup table / idempotency

### Ensuring no duplicates
- Define uniqueness: `(job_id, scheduled_time)` must be unique.
- Runs table has unique constraint or conditional write:
  - If already exists, treat as duplicate trigger.

### Backpressure & fairness
- Per-workspace token bucket:
  - `max_concurrent_runs`, `max_start_rate`
- Global capacity protection:
  - if queue lag grows, shed low-priority, delay triggers

### Failure modes and recovery
- Scheduler crash: re-scan due triggers from durable schedule store
- Queue duplicate delivery: idempotent run creation
- Controller crash mid-run: reconcile from persisted state + compute provider state

### Observability
- Scheduler lag metric: `now - scheduled_time` p50/p99
- Queue lag, consumer lag
- Run start latency, run failure reasons taxonomy
- Audit events: job created/updated, run started/cancelled

### Staff "plus" points
- Safe migrations (schema changes, rolling deploy)
- Feature flags for new scheduling algorithm
- DR plan: restore runs/jobs, rebuild derived caches

## 4.7 Design 6: Cluster Autoscaler / Lifecycle Controller

### Key ideas to cover
- Desired state vs observed state reconciliation loop
- Leases/fencing tokens
- Rate-limiting cloud APIs (to avoid throttling)
- Safety: termination protection, graceful drain
- Multi-cloud abstraction with provider-specific implementations

### Control loop sketch
1. Observe: current cluster state from DB + cloud provider + agent heartbeats
2. Decide: scale up/down based on utilization + policies
3. Act: call provider APIs
4. Persist: state transitions

### Example: safe scale-down
- Mark nodes `DRAINING`
- Stop scheduling new tasks there
- Wait for running tasks to complete or timeout
- Remove nodes
- Record events for debugging/audit

### Overload handling
- Cloud API throttling: exponential backoff + jitter
- Work queue with bounded concurrency
- Circuit breakers when provider errors spike

### Fencing token for cluster lifecycle
**Problem:** Two controllers think they own cluster `C` and both try to terminate it.

**Solution:** Use a monotonically increasing **fencing token** stored in a strongly consistent store.

- `clusters` table has `controller_epoch` (or `lease_version`)
- Controller obtains lease with `UPDATE ... WHERE controller_epoch = oldEpoch`
- Any operation (terminate, resize) must include epoch; cloud-side action is conditional

**Why it matters**
- Prevents stale controllers from making destructive calls
- Demonstrates production-grade distributed control

## 4.8 Design 7: AI Gateway for LLM/Model APIs

### Clarify requirements (ask these explicitly)
- Tenancy model: workspace/org, per-user keys?
- Supported protocols: HTTP, gRPC, streaming tokens (SSE/WebSocket)?
- Policy needs: authn/z, allowlists, PII redaction, prompt injection checks?
- Rate limiting: per-tenant, per-user, per-model, per-token?
- Logging: store prompts/responses? compliance?
- Latency SLO: p99 target? (e.g., gateway overhead < 20ms p99)
- Integration with model backends: in-house serving, third-party APIs?

### Architecture (Staff-grade)

**Control plane**
- Config service: routes, policies, limits, model endpoints
- Admin APIs + UI integration
- Versioned config + audit logs

**Data plane**
- Edge gateway service (stateless):
  - AuthN/AuthZ
  - Policy evaluation
  - Rate limits / quotas
  - Request shaping (timeouts, max tokens)
  - Routing (weighted, canary, region affinity)
  - Observability hooks (trace IDs, structured logs)
- Optional sidecars for mTLS/service identity

**Dependencies**
- Policy engine (OPA-like) or internal rules
- Redis/kv for counters (or local + periodic)
- Async pipeline for logs/telemetry (Kafka)

```
               +-------------------+
Admin/UI  ---> | Control Plane API |----+
               +-------------------+    |
                     |                  v
                     |         +-------------------+
                     +-------> | Config/Policy DB  |
                               +-------------------+

Client ---> +-------------------+      +---------------------+
           |   AI Gateway DP    |-----> | Backend Connectors  |
           | (stateless, autos) |       | (internal/3p APIs)  |
           +-------------------+      +---------------------+
              |        |
              |        +--> Metrics/Traces
              |
              +--> Async Audit/Metering Events ---> Kafka/Queue ---> Analytics/Storage
```

### Request flow (sync path)
1. Authenticate and extract `{tenant_id, principal_id, scopes}`
2. Authorize action (`ai:invoke`, model access)
3. Load cached `{policy, route, quotas}` by `(tenant_id, config_version)`
4. Admission control: per-tenant inflight limit, token bucket / token quota estimation
5. Policy evaluation: deny (403) or shape request (truncate/context cap)
6. Routing: pick backend (weighted/canary), enforce deadlines/timeouts
7. Invoke backend; stream response
8. Emit async events (usage + audit)
9. Return response with `request_id`

### Key correctness & resilience techniques
- **Deadlines** propagated to downstreams (avoid retry storms)
- **Hedged requests** only when safe (idempotent reads)
- **Circuit breakers** per backend
- **Load shedding**: if overloaded, reject early (429/503) with retry-after
- **Sampling** for prompt/response logging to control cost

### Observability (what to instrument)
- Gateway overhead latency
- Backend latency by model/provider
- Deny reasons: authz, rate limit, policy violation
- Token usage, cost attribution (per tenant/model)
- Error budget burn alerts

### Staff "extra credit"
- Multi-region routing and failover
- Safe config rollout with canaries + automatic rollback based on SLO regression
- Privacy-by-design: encryption, redaction, retention controls

## 4.9 Distributed Systems Deep Dive Q&A

### Question 1: Explain Exactly-Once Semantics

Strong answer includes:
- Idempotent writes
- Deterministic task replay
- Write-ahead logging
- Checkpointing offsets
- Atomic commit protocol

Bonus:
> Exactly-once is usually implemented as at-least-once + deduplication.

### Question 2: You have 10PB of data and metadata queries are slow. What do you optimize?

Staff-level answer:
- Cache hot metadata
- Partition metadata
- Separate control plane from data plane
- Reduce object store LIST calls
- Introduce hierarchical indexing

Bonus:
> Metadata grows superlinearly with small file explosion.

### Question 3: CAP Theorem -- In Practice?

You should say:
- It's about network partitions.
- You must choose availability or consistency during partition.
- Most systems pick AP or CP depending on role.
- Example:
  - Metadata store -> CP
  - Metrics pipeline -> AP

### Question 4: How Would You Design a Consensus Layer?

You don't need to rederive Raft. You must explain:
- Leader election
- Log replication
- Commit index
- Term concept
- Why majority quorum prevents split-brain

Mention quorum math:
> For N nodes, need floor(N/2) + 1.

### Question 5: Large Shuffle OOMing Workers

Staff-level response:
- Reduce partition size
- Spill to disk
- Enable adaptive execution
- Increase parallelism
- Pre-aggregate before shuffle

Also discuss:
- Skew detection
- Network bottlenecks

### Question 6: LSM vs B-Tree

Explain deeply:

LSM:
- Sequential writes
- Compaction cost
- Write optimized
- High read amplification

B-Tree:
- Random IO
- Balanced reads/writes
- Better for OLTP

Then connect:
> For metadata service, B-tree might win due to low write amplification and point lookups.

That connection = Staff signal.

## 4.10 Design Questions -- Interview-Ready Answers (Common Follow-Ups)

These are complete, polished answers for the follow-up questions that come up repeatedly after system design discussions. Practice delivering each in 60-90 seconds.

### "How would you add auth?"

"I'd use OAuth2 with JWT tokens. The user authenticates once through a `/auth/token` endpoint, gets a JWT, and sends it as a Bearer token on subsequent requests. FastAPI has built-in support through `OAuth2PasswordBearer` and `Depends()`. I'd verify the token signature and expiration in a dependency that can be applied to any route. For authorization, I'd use role-based access control -- the JWT claims include the user's role, and each endpoint checks whether that role has permission. The auth logic lives in a shared dependency, so adding it to a new route is just `user = Depends(get_current_user)`. For token refresh, I'd issue a short-lived access token (15 min) and a longer-lived refresh token (7 days), and provide a `/auth/refresh` endpoint."

### "How would you deploy this?"

"I'd Dockerize the app with a multi-stage build for a small, secure image. In production, I'd run Uvicorn behind Gunicorn with `2n+1` workers where `n` is the number of CPU cores. Nginx or a cloud load balancer sits in front for TLS termination, static file serving, and basic rate limiting. The CI/CD pipeline runs tests and linting on every PR. Merge to main auto-deploys to staging; promotion to production is gated on smoke tests. Database migrations run as a pre-deploy step using Alembic. I'd use health and readiness endpoints for zero-downtime deployments -- Kubernetes or the load balancer checks `/ready` before routing traffic to a new instance."

### "How would you handle a database?"

"I'd use SQLAlchemy as the ORM with async support via `asyncpg` for PostgreSQL. The repository pattern keeps database logic separate from routes -- routes call `task_repo.get_by_id(42)` instead of writing SQL inline. This makes swapping the data layer easy (which is exactly what the current in-memory implementation demonstrates). For migrations, I'd use Alembic with auto-generated migration scripts that are reviewed in PRs. Connection pooling is handled by SQLAlchemy's built-in pool -- I'd tune pool size based on the number of workers. In production, I'd add read replicas for heavy read workloads and use connection pooling through PgBouncer if needed."

### "How would you scale this?"

"The app is already stateless -- no session data in memory, no local file storage -- so horizontal scaling is straightforward. I'd start by adding instances behind a load balancer. For the database, I'd add read replicas for read-heavy workloads and use connection pooling. For frequently accessed data that doesn't change often, I'd add Redis as a caching layer with TTL-based invalidation. For heavy or long-running operations (file processing, bulk imports), I'd offload them to an async task queue like Celery with Redis or RabbitMQ as the broker. The key architectural principle is: keep the API layer thin and stateless, push complexity to specialized services."

### "What if the external API is slow?"

"First, I'd set aggressive timeouts -- don't let a slow dependency hold connections indefinitely. Then I'd implement a circuit breaker: after N consecutive failures, stop calling the external API for a cooldown period and return a cached response or a degraded result instead. For retries, I'd use exponential backoff with jitter to avoid thundering herd problems. If the external data doesn't need to be real-time, I'd cache it in Redis with a TTL and serve from cache when possible. The dependency injection pattern in the code makes all of this testable -- I can swap in a caching client or a circuit breaker wrapper without changing the route logic."

### "How would you monitor this in prod?"

"Three layers: structured JSON logs shipped to a centralized system like Datadog or CloudWatch for search and alerting. Prometheus metrics exposed at `/metrics` for request count, error rate, and latency percentiles (P50, P95, P99) -- I'd alert on P99 latency spikes and error rate thresholds. OpenTelemetry traces for request flow across services, especially if we go multi-service. The request ID middleware we already have is the foundation for trace correlation. I'd set up dashboards showing the RED metrics (Rate, Errors, Duration) per endpoint and alert the on-call engineer if error rate exceeds 1% or P99 exceeds 2 seconds."

### "How would you handle file uploads at scale?"

"I wouldn't store files on the API server. Instead, I'd generate presigned URLs for direct upload to S3 (or equivalent object storage). The flow is: client calls our API to get a presigned upload URL, client uploads directly to S3, S3 notifies our API (via webhook or SQS) when the upload is complete, then we process the file asynchronously via a Celery worker. This keeps the API server from being a bottleneck for large files. For the current implementation, `UploadFile` streams the file in chunks so it doesn't load the entire file into memory, but at real scale you'd still want the presigned URL pattern."

---

# SECTION 5: DATABRICKS DOMAIN KNOWLEDGE

## 5.1 Quick Reference Card

| Component | What | Why It Matters |
|-----------|------|---------------|
| **Delta Lake** | ACID storage on Parquet + transaction log | Core of every Databricks workload |
| **Unity Catalog** | Unified governance for data + AI | Single security, lineage, sharing |
| **Photon** | C++ vectorized query engine | 2-12x faster for SQL/DataFrame ops |
| **DLT/Lakeflow** | Declarative ETL + data quality rules | Managed pipelines with recovery semantics |
| **Structured Streaming** | Micro-batch/continuous stream processing | Exactly-once on Delta Lake sinks |
| **Auto Loader** | Incremental file ingestion | Efficiently discovers new cloud files |
| **AQE** | Runtime query re-optimization | Auto-coalesce, skew handling, join conversion |
| **MLflow** | ML lifecycle (tracking, models, serving) | Open-source model registry + deployment |
| **Mosaic AI** | GenAI (Vector Search, agents, fine-tuning) | RAG, LLM deployment on enterprise data |
| **Liquid Clustering** | Auto-optimizing data layout | Replaces manual partitioning + Z-ORDER |

## 5.2 Spark Internals (Senior/Staff Depth)

### Memory Model
```
Executor JVM Heap (spark.executor.memory)
|-- Reserved Memory (300MB fixed)
|-- User Memory (1 - spark.memory.fraction) -- UDFs, metadata
|-- Unified Memory (spark.memory.fraction = 0.6)
    |-- Storage Memory (cached data, broadcast variables)
    |-- Execution Memory (shuffles, joins, sorts, aggregations)

    Storage and Execution share the pool. Execution can evict
    storage but not vice versa. This prevents OOM during shuffles
    while keeping frequently accessed data cached.
```

### Shuffle Deep Dive
```
Stage 1 (Map side)                    Stage 2 (Reduce side)
Task A -> writes partitioned           Task X reads partition 0
  output to local disk                  from ALL map tasks
  (one file per reduce partition)     Task Y reads partition 1
Task B -> same                           from ALL map tasks
Task C -> same                         ...

Shuffle is the MOST expensive operation in Spark.
It involves: serialization -> disk write -> network transfer ->
             disk read -> deserialization

Key configs:
- spark.sql.shuffle.partitions (default 200) -- number of reduce tasks
- AQE auto-coalesces to fewer partitions if data is small
```

### Performance Tuning Checklist
- [ ] **Predicate pushdown**: Filters pushed to scan level (skip files/partitions)
- [ ] **Column pruning**: Only read columns needed by query
- [ ] **Broadcast joins**: Small dimension tables broadcast to all executors
- [ ] **Partition pruning**: Skip partitions not matching filter predicates
- [ ] **Z-ORDER / Liquid Clustering**: Co-locate related data for better pruning
- [ ] **AQE enabled**: Runtime optimization (always on in Databricks)
- [ ] **Caching**: `df.cache()` for DataFrames reused multiple times
- [ ] **Avoid UDFs**: Use built-in functions (UDFs break Catalyst optimization)

## 5.3 Spark/Delta Crash Course (from zero)

### Spark essentials you must be able to explain
- Driver plans execution; executors run tasks
- Transformations are lazy; actions trigger jobs
- Shuffles are expensive (network + disk spill) and cause tail latency
- Partition count affects parallelism and overhead
- Structured streaming uses micro-batches + checkpointing

### Delta essentials you must be able to explain
- Delta = Parquet + transaction log (`_delta_log`)
- Optimistic concurrency: read snapshot -> write files -> commit log entry -> conflict detect/retry
- Small files problem and mitigation
- MERGE for idempotent updates
- VACUUM retention affects time travel

### Delta Lake fundamentals (must be crisp)

#### Transaction log + optimistic concurrency
- Delta uses an **append-only transaction log** (`_delta_log`).
- Writers:
  1. Read snapshot (version N)
  2. Write new data files
  3. Attempt commit (new log entry version N+1)
  4. Conflict detection and retry if necessary

#### Common Delta interview topics
- **Small files problem**: causes slow reads, high metadata overhead
  Mitigation: `OPTIMIZE`, auto compaction, partition sizing, Z-order where applicable
- **Partitioning**: trade-off between pruning and too many partitions
- **Schema evolution**: add columns, type changes (safe vs unsafe)
- **MERGE INTO** semantics and performance
- **VACUUM** and retention; implications for time travel
- **Change Data Feed (CDF)**: incremental consumption patterns

#### Staff-level "integration" insight (important)
If you design a service that triggers Delta writes (e.g., embedding tables, feature tables):
- You must plan for **commit retries**, idempotency, and avoiding duplicate outputs.
- You should prefer patterns like:
  - deterministic output paths
  - dedup keys in table
  - transactional semantics (e.g., write + commit only once)

### Cloud object storage realities
- Eventual consistency quirks (less today, but still design defensively)
- LIST consistency and performance
- Rename = copy+delete in object stores
- Cost: request cost + egress + small files problem

### "New but credible" framing (use in interview)
"I'm newer to Spark/Delta, but I understand the execution model (partitions/shuffles) and Delta's transaction log + optimistic concurrency. I've practiced safe incremental pipelines using MERGE and checkpointed streaming patterns."

## 5.4 Spark/Delta Interview Q&A -- 20 Prompts

Use these as 10-minute daily oral drills.

1. **What is Spark's execution model?**
   Driver plans work; executors run tasks on partitions; jobs -> stages -> tasks.

2. **Transformation vs action?**
   Transformations are lazy; actions trigger execution.

3. **What is a shuffle and why expensive?**
   Data redistribution across executors; network + disk spill; causes tail latency.

4. **What operations trigger shuffles?**
   joins, groupBy/agg, distinct, orderBy, repartition.

5. **How does partition count affect performance?**
   Too few underutilizes; too many adds overhead; aim for balanced partition sizes.

6. **What is data skew?**
   Uneven key distribution causes straggler tasks; mitigations: salting, AQE, skew hints.

7. **What is Structured Streaming checkpointing?**
   Stores progress/state so restarts resume without double-processing (under assumptions).

8. **Exactly-once vs exactly-once effect?**
   Spark can replay; correctness depends on idempotent sink or transactional sink.

9. **What is Delta Lake?**
   Parquet + transaction log enabling ACID-ish transactions, schema enforcement/evolution, time travel.

10. **How does Delta commit work?**
    Optimistic: read snapshot -> write data files -> append log entry; detect conflicts and retry.

11. **What conflicts can occur in Delta?**
    Concurrent writes to same data/partitions; schema changes; metadata conflicts.

12. **What is the small files problem?**
    Too many small files increase planning/metadata overhead and tasks -> slower queries.

13. **How do you mitigate small files?**
    Compaction (OPTIMIZE on Databricks), write tuning, repartitioning, auto-compaction.

14. **What is OPTIMIZE?**
    Compacts many small files into fewer larger ones for better scan efficiency.

15. **What is VACUUM?**
    Removes old files no longer needed after retention; affects time travel.

16. **What is time travel?**
    Read older table versions by referencing earlier snapshots/log versions.

17. **What is MERGE used for?**
    Upserts; helpful for idempotent "apply changes keyed by id" patterns.

18. **What is Change Data Feed (CDF)?**
    Delta feature to read row-level changes between versions for incremental pipelines.

19. **How would you build an incremental pipeline from Delta safely?**
    Consume CDF/stream with checkpoint; write derived table with MERGE keyed by stable IDs.

20. **How would you debug a slow Spark job?**
    Identify shuffle stages, skew, spilled tasks; check partition sizes; review physical plan; reduce shuffles or rebalance.

---

# SECTION 6: AI PLATFORM SPECIFICS

## 6.1 Scala Fundamentals (If You Don't Know Scala)

Databricks backend is primarily Scala. You likely won't code in Scala during the interview (Python is fine), but demonstrating Scala fluency is a strong signal.

```scala
// Key Scala concepts for Databricks backend work:

// Case classes (immutable data containers -- used everywhere)
case class InferenceRequest(modelId: String, input: Array[Float], timestamp: Long)
case class InferenceResponse(output: Array[Float], latencyMs: Long)

// Pattern matching (Scala's superpower)
def routeRequest(req: InferenceRequest): Endpoint = req.modelId match {
  case id if id.startsWith("llm-") => LLMEndpoint(id)
  case id if id.startsWith("embed-") => EmbeddingEndpoint(id)
  case _ => DefaultEndpoint
}

// Futures (async programming -- core of serving infra)
import scala.concurrent.{Future, ExecutionContext}
implicit val ec: ExecutionContext = ExecutionContext.global

def serve(req: InferenceRequest): Future[InferenceResponse] = Future {
  val model = loadModel(req.modelId)
  val output = model.predict(req.input)
  InferenceResponse(output, System.currentTimeMillis - req.timestamp)
}

// For comprehensions with Futures (chaining async operations)
def enrichAndServe(req: InferenceRequest): Future[InferenceResponse] = for {
  features <- fetchFeatures(req.userId)       // async DB call
  enriched <- enrichInput(req.input, features) // async transform
  response <- serve(enriched)                  // async inference
} yield response

// Traits (interfaces -- used for service abstractions)
trait ModelServer {
  def predict(input: Array[Float]): Future[Array[Float]]
  def healthCheck(): Future[Boolean]
}

// Akka actors / HTTP (common in Databricks services)
// Know conceptually: actor model, message passing, supervision
```

## 6.2 ML Infrastructure Concepts (Must Know)

You're building infrastructure FOR ML, not doing ML yourself. Know these patterns:

### Model Serving Architecture
```
Client Request
    |
    v
+-----------------+
|   AI Gateway     | <- Rate limiting, auth, routing, logging, guardrails
|   (your code)    |
+--------+--------+
         |
    +----+-----+
    v          v
+--------+ +--------+
| Model  | | Model  | <- Model endpoints (GPU pods / serverless)
| EP 1   | | EP 2   |
+--------+ +--------+
    |          |
    v          v
+--------+ +--------+
| GPU    | | GPU    | <- Actual compute (NVIDIA A100/H100)
| Pool   | | Pool   |
+--------+ +--------+
```

### Key infrastructure patterns to know
- **Request batching**: Accumulate multiple inference requests, send as batch to GPU (higher throughput, slightly higher latency). Trade-off: batch size vs latency SLA.
- **Model caching / warm pools**: Keep models loaded in GPU memory. Cold start = loading model from storage to GPU (~30s for large LLMs). Warm pool = pre-loaded instances.
- **Auto-scaling**: Scale GPU instances based on queue depth, latency percentiles, or request rate. Challenge: GPU instances are expensive and slow to start.
- **Multi-model serving**: Multiple models on same GPU (if they fit). Multiplexing / time-sharing GPU memory.
- **Canary deployments**: Route 5% of traffic to new model version, monitor metrics, gradually increase.
- **A/B testing**: Route traffic to different model versions based on experiment configuration.

### AI Gateway (what you'll build)
- Unified API for multiple LLM providers (OpenAI, Anthropic, Cohere, Databricks-hosted models)
- Request routing based on cost, latency, availability
- Rate limiting per user/organization
- Guardrails (content filtering, PII detection)
- Logging and observability (token usage, latency, error rates)
- Fallback: if primary provider fails, route to secondary
- Caching: identical prompts -> cached responses

### MLflow Internals
- **Tracking server**: REST API for logging experiments (params, metrics, artifacts)
- **Model registry**: Versioned model storage with stage transitions (staging -> production)
- **Model serving**: Deploy registered models as REST endpoints
- **Storage**: Artifacts in cloud object storage, metadata in relational DB (MySQL/Postgres)

## 6.3 Distributed Systems for AI Serving

### Key concepts for this role specifically

```
GPU Orchestration:
- GPU scheduling (bin-packing models onto GPUs based on memory)
- GPU memory management (VRAM is the bottleneck, not compute)
- Multi-GPU inference (tensor parallelism for large LLMs)
- KV-cache management for LLM serving (memory grows with context length)

Real-time Serving:
- gRPC vs REST for model endpoints (gRPC for internal, REST for external)
- Connection pooling and keep-alive for backend model servers
- Circuit breaker pattern (stop sending requests to failing endpoints)
- Bulkhead pattern (isolate failures in one model from affecting others)
- Backpressure handling (what happens when GPU queue is full?)

Observability:
- Latency percentiles (p50, p95, p99) -- not just averages
- Token throughput (tokens/second) for LLM serving
- GPU utilization, memory utilization
- Error rates by model, by provider, by customer
- Distributed tracing (follow a request through Gateway -> Router -> Model EP -> GPU)
```

## 6.4 RAG (Retrieval-Augmented Generation)

```python
# Complete RAG Pipeline Architecture
"""
Documents -> Chunking -> Embedding -> Vector Store -> Retrieval -> LLM -> Answer

Step 1: Document Processing
- Load docs (PDF, HTML, Markdown, structured data)
- Chunk into segments (recursive character splitting, semantic chunking)
- Chunk size: 512-1024 tokens typical. Overlap: 50-200 tokens.

Step 2: Embedding
- Convert chunks to dense vectors (768-1536 dimensions)
- Models: OpenAI text-embedding-3-small, BGE, GTE, E5
- On Databricks: Foundation Model APIs for embeddings

Step 3: Vector Store
- Index embeddings for fast similarity search
- Databricks: Mosaic AI Vector Search (managed)
- Alternatives: FAISS, Pinecone, Weaviate, Chroma

Step 4: Retrieval
- Given user query, embed it, find top-K similar chunks
- Similarity: cosine similarity, dot product, L2 distance
- Reranking: cross-encoder reranker for precision (Cohere, BGE-reranker)

Step 5: Generation
- Stuff retrieved context into LLM prompt
- LLM generates answer grounded in retrieved context
"""

# Databricks RAG implementation
from databricks.vector_search.client import VectorSearchClient

# Create vector search index
vsc = VectorSearchClient()
index = vsc.create_delta_sync_index(
    endpoint_name="my-endpoint",
    index_name="catalog.schema.docs_index",
    source_table_name="catalog.schema.docs_chunked",
    pipeline_type="TRIGGERED",
    primary_key="chunk_id",
    embedding_source_column="chunk_text",
    embedding_model_endpoint_name="databricks-bge-large-en"
)

# Query the index
results = index.similarity_search(
    query_text="What is the refund policy?",
    columns=["chunk_text", "doc_title", "page_num"],
    num_results=5
)
```

### RAG Optimization Techniques (Senior-Level Knowledge)
- **Chunking strategies**: Fixed-size, recursive, semantic (embed sentences, cluster similar ones), document-structure-aware (respect headings/tables)
- **Hybrid search**: Combine dense (vector) + sparse (BM25/keyword) retrieval -> better recall
- **Query transformation**: Rewrite user query for better retrieval (HyDE -- hypothetical document embedding, query decomposition for complex questions)
- **Reranking**: Two-stage: fast vector search (recall) -> cross-encoder rerank (precision)
- **Contextual compression**: Summarize retrieved chunks before stuffing into prompt
- **Parent-child chunking**: Index small chunks for precision, retrieve parent (larger) chunk for context
- **Metadata filtering**: Pre-filter by date, source, category before vector search
- **Evaluation**: Faithfulness (is answer supported by context?), relevance (did we retrieve the right docs?), answer quality (is it actually helpful?)

## 6.5 AI Agents & Multi-Agent Systems

```python
# Agent Architecture on Databricks (Agent Framework / Agent Bricks)
"""
Agent = LLM + Tools + Memory + Orchestration

Tools: Functions the agent can call
- SQL queries (Text2SQL)
- API calls (weather, CRM, internal services)
- Code execution (Python sandbox)
- Vector search (RAG)
- Other agents (multi-agent delegation)

Orchestration patterns:
1. ReAct (Reason + Act): LLM thinks, picks tool, observes result, repeats
2. Plan-and-Execute: LLM makes full plan, executor runs each step
3. Multi-agent: Specialized agents (researcher, coder, reviewer) collaborate
"""
```

## 6.6 Fine-Tuning

```python
# When to fine-tune vs RAG vs prompt engineering:
"""
Prompt Engineering: First attempt. Zero cost. Works for simple tasks.
RAG: When you need grounding in specific documents/data. No training needed.
Fine-tuning: When you need:
  - Consistent output format/style
  - Domain-specific language understanding
  - Smaller, faster, cheaper model that matches larger model quality
  - Knowledge that's too voluminous for context window

Fine-tuning on Databricks:
- Mosaic AI Model Training (serverless)
- Supports: Llama, Mistral, DBRX, etc.
- Data format: JSONL with instruction/response pairs
- Methods: Full fine-tune, LoRA (Low-Rank Adaptation), QLoRA
"""

# LoRA fine-tuning (conceptual -- know the trade-offs)
"""
Full fine-tune: Update ALL model weights
  - Best quality, most expensive, risk of catastrophic forgetting
  - Requires lots of GPU memory (model + optimizer states)

LoRA: Freeze base model, train small adapter matrices
  - Much cheaper (train ~0.1% of parameters)
  - Faster training, lower memory
  - Can swap adapters for different tasks
  - Slightly lower quality ceiling

QLoRA: LoRA + 4-bit quantization of base model
  - Even lower memory (fine-tune 70B model on single GPU)
  - Slight quality trade-off from quantization
"""
```

## 6.7 Text2SQL

```python
# Text2SQL Architecture (common customer request)
"""
User Question -> Schema Retrieval -> SQL Generation -> Execution -> NL Response

Key challenges:
1. Schema understanding: Which tables/columns are relevant?
2. Complex queries: Joins, aggregations, window functions, subqueries
3. Ambiguity: "revenue" could mean gross, net, or EBITDA
4. Safety: Prevent SQL injection, limit to read-only queries
"""

# Production Text2SQL pattern
def text_to_sql(question, catalog, schema):
    # 1. Retrieve relevant table schemas
    relevant_tables = get_relevant_tables(question, catalog, schema)

    # 2. Build prompt with schema context
    prompt = f"""Given the following database schema:
    {format_schemas(relevant_tables)}

    Write a SQL query to answer: {question}

    Rules:
    - Use only the tables and columns shown above
    - Return valid Spark SQL
    - Include appropriate JOINs and GROUP BYs
    - Handle NULL values appropriately
    """

    # 3. Generate SQL
    sql = llm.generate(prompt)

    # 4. Validate (syntax check, no writes, referenced tables exist)
    validated_sql = validate_and_sanitize(sql)

    # 5. Execute and format response
    results = spark.sql(validated_sql)
    return format_natural_language(question, sql, results)
```

## 6.8 Production GenAI -- Evaluation & LLMOps

```python
# MLflow LLM Evaluation (you'll use this daily)
import mlflow

# Evaluate a RAG pipeline
eval_data = pd.DataFrame({
    "questions": ["What's the return policy?", "How do I cancel?"],
    "ground_truth": ["30-day returns for unused items", "Cancel in Settings > Account"],
    "retrieved_context": [rag_context_1, rag_context_2]
})

results = mlflow.evaluate(
    model=rag_pipeline,
    data=eval_data,
    model_type="question-answering",
    evaluators="default",
    extra_metrics=[
        mlflow.metrics.genai.faithfulness(),
        mlflow.metrics.genai.relevance(),
        mlflow.metrics.genai.answer_similarity()
    ]
)

# Key production concerns:
"""
1. Monitoring: Track answer quality over time (drift detection)
2. Guardrails: Input/output filtering (PII, toxicity, off-topic)
3. Feedback loops: Thumbs up/down -> retraining data
4. Cost management: Token usage tracking, model routing by complexity
5. Latency SLAs: p95 < 3s for interactive applications
6. Versioning: Track which model + prompt + retrieval config produced each answer
"""
```

## 6.9 Classical ML (Still Tested)

```python
# They expect strong fundamentals -- don't over-index on GenAI

# Scikit-learn pipeline (production pattern)
from sklearn.pipeline import Pipeline
from sklearn.preprocessing import StandardScaler, OneHotEncoder
from sklearn.compose import ColumnTransformer
from sklearn.ensemble import GradientBoostingClassifier
from sklearn.model_selection import cross_val_score
import pandas as pd

# Feature engineering pipeline
numeric_features = ['age', 'income', 'account_age']
categorical_features = ['region', 'plan_type']

preprocessor = ColumnTransformer(transformers=[
    ('num', StandardScaler(), numeric_features),
    ('cat', OneHotEncoder(handle_unknown='ignore'), categorical_features)
])

model = Pipeline([
    ('preprocessor', preprocessor),
    ('classifier', GradientBoostingClassifier(n_estimators=200, max_depth=5))
])

# Cross-validation
scores = cross_val_score(model, X_train, y_train, cv=5, scoring='roc_auc')

# MLflow tracking
with mlflow.start_run():
    model.fit(X_train, y_train)
    mlflow.log_metric("cv_auc_mean", scores.mean())
    mlflow.sklearn.log_model(model, "churn_model")

# Key ML concepts to review:
# - Bias-variance trade-off
# - Cross-validation strategies (K-fold, stratified, time-series)
# - Feature importance and selection
# - Handling imbalanced data (SMOTE, class weights, threshold tuning)
# - Regularization (L1, L2, elastic net)
# - Ensemble methods (bagging, boosting, stacking)
# - Hyperparameter tuning (grid search, random search, Bayesian opt)
```

---

# SECTION 7: STAFF-LEVEL ENGINEERING

## 7.1 Reliability Engineering (SRE-grade Expectations)

### SLI/SLO and error budgets
Be ready to define:
- **Availability**: e.g., `successful_requests / total_requests`
- **Latency**: p50/p95/p99; explicitly pick what matters
- **Durability/correctness** SLIs (e.g., "no lost job runs")

#### Staff-level example: SLO for "Run Start"
- SLI: `% of scheduled runs that transition to RUNNING within 2 minutes`
- SLO: 99.5% monthly
- Error budget policy: if burned too quickly -> freeze risky deploys, prioritize reliability work

### Observability that actually debugs incidents
- **Tracing**: request ID propagation across API -> scheduler -> controller -> provider
- **Structured logs**: include tenant/workspace/job/run IDs
- **Metrics**:
  - queue lag
  - state transition counters
  - retries by reason
  - provider error codes
  - saturation metrics (thread pools, DB connections)

### Staff-level incident story rubric (prepare 2-3)
Use a crisp structure:
1. Symptoms and impact
2. Immediate mitigation
3. Root cause (technical and process)
4. Corrective actions (short-term + long-term)
5. Learnings / prevention

## 7.2 Performance Engineering (p99 mindset)

### Know how to find bottlenecks
- Break down latency:
  - network
  - serialization
  - downstream calls
  - DB queries
  - lock contention
  - GC pauses
- Use tracing + profiling + query plans

#### Staff-level example: p99 regression in "List Runs"
- Identify that p99 is dominated by DB query scanning many partitions
- Fix with:
  - composite index `(workspace_id, job_id, created_at DESC)`
  - cursor pagination
  - caching "latest run per job" as a materialized view / separate table updated transactionally

### Caching patterns (and pitfalls)
- Cache-aside vs write-through
- Negative caching
- TTL tuning
- Avoid cache stampede:
  - singleflight / request coalescing
  - probabilistic early refresh

### Real-time serving & latency engineering
- Tail latency causes: GC, queueing, lock contention, cold cache, noisy neighbors
- Techniques:
  - admission control
  - concurrency limits
  - request prioritization (interactive vs batch)
  - batching (LLM tokens)
  - warm pools + preloading artifacts
  - autoscaling signals (QPS, queue depth, GPU utilization)

## 7.3 Security & Compliance (Staff-level baseline)

### AuthN/AuthZ
- OAuth/OIDC flows at a high level
- JWT validation and key rotation
- Service-to-service auth: mTLS, SPIFFE-like identity
- RBAC vs ABAC

#### Staff-level example: authorization for multi-tenant resources
Resource: `JobRun {workspace_id, job_id, run_id}`
- Policy: a principal can access only within workspace + requires permission `jobs:read`
- Implementation:
  - Extract principal + workspace context
  - Authorize with policy engine / centralized authz service
  - Enforce row-level constraints at query time (`WHERE workspace_id = ?`)

### Secrets management
- Never store plaintext secrets
- Envelope encryption (KMS-managed keys)
- Rotation, audit access

### Auditability
- Immutable audit log events with:
  - actor
  - action
  - resource
  - timestamp
  - result
  - request id
- Ensure logs are tamper-resistant and retained per compliance needs

### OAuth2 + JWT Authentication Flow (FastAPI Implementation Sketch)

A concrete example of how auth works in a Python/FastAPI backend -- useful for follow-up discussions in system design rounds:

1. Client sends username/password to `POST /auth/token`
2. Server verifies credentials, generates a JWT (JSON Web Token)
3. JWT contains claims: `{"sub": "user_id", "role": "admin", "exp": 1700000000}`
4. Client sends JWT in `Authorization: Bearer <token>` on every request
5. Server validates the JWT signature and checks expiration

```python
from fastapi.security import OAuth2PasswordBearer
from fastapi import Depends, HTTPException

oauth2_scheme = OAuth2PasswordBearer(tokenUrl="/auth/token")

def get_current_user(token: str = Depends(oauth2_scheme)):
    # Decode and validate the JWT
    # If invalid or expired, raise 401
    # Return the user object
    ...

@router.get("/tasks/")
def list_tasks(user = Depends(get_current_user)):
    # Only authenticated users reach this code
    # user.role can be checked for authorization (RBAC)
    ...
```

**Key points**:
- `OAuth2PasswordBearer` automatically reads the `Authorization: Bearer <token>` header
- `Depends(get_current_user)` makes auth a dependency -- easy to add to any route
- **Authentication** (who are you?) vs **Authorization** (what can you do?) are separate concerns
- RBAC (Role-Based Access Control): "Admins can delete, editors can update, viewers can only read"

### Input Validation as Security

```python
class TaskCreate(BaseModel):
    title: str = Field(..., min_length=1, max_length=200)
```

This isn't just UX -- it's security. Without `max_length`, a malicious client could send a 10GB title and crash your server (denial of service). Without `min_length`, they could create resources with empty names that break downstream logic.

Pydantic validation also prevents **mass assignment attacks**. Because each endpoint has a specific model (`TaskCreate` for POST, `TaskUpdate` for PATCH), a client can't sneak in fields like `{"title": "Hack", "is_admin": true}` -- Pydantic ignores fields not in the model.

## 7.4 Common Mistakes That Prevent Staff Leveling

- Jumping to solutions too quickly
- No tradeoffs discussion
- No failure-mode analysis
- Ignoring operational realities
- Shallow knowledge of storage engines
- Weak concurrency understanding

## 7.5 Staff-Level Signal Checklist

You're ready if you can:

- Explain LSM trees vs B-Trees deeply
- Design a 10PB data ingestion system
- Explain exactly-once semantics clearly
- Discuss quorum math confidently
- Talk about memory fragmentation
- Explain shuffle internals in Spark
- Propose observability strategy
- Define SLOs and design to them (p99 latency, availability, freshness)
- Make systems safe under retries (idempotency, dedup, state machines)
- Think in multi-tenant + fairness + cost controls
- Cover the "boring but critical" pieces: observability, rollout, backout, migrations
- Communicate tradeoffs crisply and lead with first principles

## 7.6 API Design & Contracts (Staff-Level)

Mid-level engineers build endpoints. Staff engineers design **contracts** -- the agreement between your API and every client that will ever consume it. A poorly designed contract creates tech debt that compounds with every new consumer.

### Versioning

```python
router = APIRouter(prefix="/v1/tasks", tags=["Tasks"])
```

**What it does**: Prefixes every route in this router with `/v1/tasks`.

**Why it matters**: Once a client integrates with your API, changing the response shape or removing a field is a **breaking change**. Versioning lets you evolve the API without breaking existing clients.

**Two main strategies**:
- **URL-based** (`/v1/tasks`): Simple, visible, easy to route. Most common. This is what you should default to in an interview.
- **Header-based** (`Accept: application/vnd.myapi.v2+json`): Cleaner URLs, but harder to test in a browser and more complex to route.

**What to say in an interview**: "I'd version from day one. It costs almost nothing upfront but saves you from painful migrations later. URL-based is my default because it's explicit and easy to route at the load balancer level."

### Consistent Error Format

```python
# Instead of this (inconsistent):
raise HTTPException(status_code=404, detail="Task not found")
# Sometimes returns: {"detail": "Task not found"}
# Sometimes returns: {"error": "not found"}
# Sometimes returns: a plain string

# Do this (consistent):
class AppException(Exception):
    def __init__(self, status_code: int, detail: str, error_code: str):
        self.status_code = status_code
        self.detail = detail
        self.error_code = error_code
```

**Why it matters**: Every consumer of your API (frontend, mobile app, third-party integration) needs to write error handling code. If your errors are inconsistent, every client has to write special cases. A consistent error envelope means clients can write **one** error handler.

**The error envelope pattern**:
```json
{
    "detail": "Task with id 42 not found",
    "error_code": "TASK_NOT_FOUND",
    "timestamp": "2025-01-15T10:30:00"
}
```

- `detail`: Human-readable message for logging/debugging
- `error_code`: Machine-readable code that clients can `switch` on. This is critical -- clients shouldn't parse human-readable strings to determine error type.
- `timestamp`: When the error occurred. Useful for debugging across time zones and correlating with server logs.

**What to say**: "I always define a structured error envelope. It lets frontend developers write a single error handler instead of special-casing every endpoint."

### PUT vs PATCH

```python
# PUT -- replaces the ENTIRE resource
@router.put("/{task_id}")
def replace_task(task_id: int, task: TaskCreate):
    # Every field is required. Missing fields are set to defaults.
    # If you don't send "description", it becomes None.
    ...

# PATCH -- updates ONLY the fields you send
@router.patch("/{task_id}")
def update_task(task_id: int, task_update: TaskUpdate):
    # Only fields present in the request body are changed.
    # Everything else stays the same.
    update_data = task_update.model_dump(exclude_unset=True)
    ...
```

**The key line**: `task_update.model_dump(exclude_unset=True)`

- `model_dump()` converts the Pydantic model to a dictionary
- `exclude_unset=True` is the critical part -- it only includes fields the client **actually sent**. If the client sends `{"title": "New title"}`, this returns `{"title": "New title"}` -- not `{"title": "New title", "description": None, "priority": None, "completed": None}`.
- Without `exclude_unset=True`, you'd accidentally null out every field the client didn't send.

**What to say**: "This is technically PATCH semantics since we're doing partial updates. PUT would require the client to send the complete resource, which is rarely what you want in practice."

### Pagination

```python
@router.get("/", response_model=list[TaskResponse])
def list_tasks(
    skip: int = Query(0, ge=0),      # offset -- how many to skip
    limit: int = Query(10, ge=1, le=100),  # page size -- capped at 100
):
    results = list(tasks_db.values())
    return results[skip : skip + limit]
```

**Two pagination strategies**:

**Offset-based** (simple): Simple, stateless, works with any database. Problem: if items are inserted/deleted between pages, you can miss items or see duplicates. Also, `OFFSET 100000` is slow in SQL.

**Cursor-based**: Instead of `skip=20`, you send `after=last_item_id`. The server returns items after that ID. No missed items, constant performance regardless of page depth. More complex to implement.

**What to say**: "I'm using offset pagination for simplicity here. In production with large datasets, I'd switch to cursor-based pagination because offset gets slow at depth and can produce inconsistent results during concurrent writes."

## 7.7 Error Handling Philosophy (Staff-Level)

### Custom Exception Hierarchy

```python
class AppException(Exception):
    """Base application exception with structured error response."""
    def __init__(self, status_code: int, detail: str, error_code: str):
        self.status_code = status_code
        self.detail = detail
        self.error_code = error_code
```

**Why a base class?**: Every custom exception inherits from `AppException`. This means you only need **one** exception handler registered with FastAPI that catches all your custom errors.

```python
class NotFoundException(AppException):
    def __init__(self, resource: str, resource_id: int):
        super().__init__(
            status_code=404,
            detail=f"{resource} with id {resource_id} not found",
            error_code=f"{resource.upper()}_NOT_FOUND",
        )
```

**Why parameterized**: `NotFoundException("Task", 42)` produces `detail`: "Task with id 42 not found" and `error_code`: "TASK_NOT_FOUND". The same class works for any resource.

```python
class ExternalServiceException(AppException):
    def __init__(self, service: str, detail: str = "Service unavailable"):
        super().__init__(
            status_code=502,
            detail=f"External service '{service}' failed: {detail}",
            error_code="EXTERNAL_SERVICE_ERROR",
        )
```

**Why 502 and not 500?**:
- **500** means "our code broke" -- the bug is in your service
- **502** means "an upstream dependency broke" -- the bug is in something you called

This distinction is critical for on-call engineers. A spike in 500s means "look at our code." A spike in 502s means "check our dependencies."

### The Exception Handler

```python
async def app_exception_handler(request: Request, exc: AppException):
    return JSONResponse(
        status_code=exc.status_code,
        content={
            "detail": exc.detail,
            "error_code": exc.error_code,
            "timestamp": datetime.utcnow().isoformat(),
        },
    )

app.add_exception_handler(AppException, app_exception_handler)
```

This single registration handles `NotFoundException`, `ExternalServiceException`, and any future exceptions -- because they all inherit from `AppException`.

### 4xx vs 5xx -- The Mental Model

| Code | Meaning | Who's at fault? | Example |
|---|---|---|---|
| 400 | Bad Request | Client sent garbage | Malformed JSON body |
| 404 | Not Found | Client asked for something that doesn't exist | `GET /tasks/9999` |
| 409 | Conflict | Client's request conflicts with current state | Duplicate username |
| 422 | Unprocessable Entity | Client's JSON is valid but content fails validation | `{"title": ""}` with min_length=1 |
| 429 | Too Many Requests | Client is sending too fast | Rate limited |
| 500 | Internal Server Error | Server bug | Unhandled exception in your code |
| 502 | Bad Gateway | Upstream service returned an error | External API returned 500 |
| 504 | Gateway Timeout | Upstream service didn't respond in time | External API hung |

**Why FastAPI uses 422 instead of 400**: FastAPI follows RFC 4918. The request body is syntactically valid JSON (so it's not "bad" in the HTTP sense), but the content fails semantic validation.

## 7.8 Configuration & Environment (Staff-Level)

### Pydantic BaseSettings

```python
from pydantic_settings import BaseSettings

class Settings(BaseSettings):
    app_name: str = "Task Manager API"
    debug: bool = False
    external_api_url: str = "https://jsonplaceholder.typicode.com"
    api_timeout: float = 10.0

    class Config:
        env_file = ".env"

settings = Settings()
```

**How it works**:
- Inherits from `BaseSettings`, which automatically reads environment variables. Field `external_api_url` maps to env var `EXTERNAL_API_URL` (uppercased automatically).
- Each field has a type and a default. If the env var isn't set, the default is used. If the env var IS set, it overrides the default.
- `debug: bool = False`: Pydantic automatically coerces `DEBUG=true`, `DEBUG=1`, `DEBUG=True` all to Python `True`.
- `class Config: env_file = ".env"`: Also reads from a `.env` file for local development. In production, you'd set real env vars instead.
- `settings = Settings()`: Instantiated once at module level. Imported everywhere else as `from config import settings`.

**Why this matters**:

```python
# BAD -- hardcoded values
client = httpx.Client(base_url="https://jsonplaceholder.typicode.com", timeout=10.0)

# GOOD -- config-driven
client = httpx.Client(base_url=settings.external_api_url, timeout=settings.api_timeout)
```

The config-driven version can be changed per environment (dev, staging, production) without modifying code.

**What to say**: "Configuration lives in environment variables, loaded through Pydantic BaseSettings for type safety. In production, these come from the deployment environment or a secrets manager like HashiCorp Vault. Locally I use a `.env` file that's gitignored."

## 7.9 Logging & Observability (Staff-Level)

### Logging Setup

```python
import logging
logging.basicConfig(
    level=logging.DEBUG if settings.debug else logging.INFO,
    format="%(asctime)s | %(levelname)s | %(name)s | %(message)s",
)
logger = logging.getLogger(__name__)
```

- `logging.basicConfig(...)`: Configures the root logger. Only needs to happen once, typically in `main.py`.
- `level=logging.DEBUG if settings.debug else logging.INFO`: In debug mode, log everything. In production, skip DEBUG-level noise.
- `logger = logging.getLogger(__name__)`: Creates a logger named after the current module. You can filter logs by module.

### Structured Logging Context

```python
logger.info("Task created", extra={"task_id": new_id, "title": task.title})
logger.error("External API failed", exc_info=True)
```

- `extra={...}`: Attaches structured metadata to the log entry. In production with a JSON log formatter, this becomes searchable in tools like Datadog, Splunk, or CloudWatch.
- `exc_info=True`: Includes the full Python traceback in the log. Only use this in `except` blocks.

**Why `logging` instead of `print()`**:
- `print()` goes to stdout with no metadata -- no timestamp, no level, no module name
- `print()` can't be filtered, can't be routed, doesn't integrate with monitoring tools

### Request ID Middleware

```python
@app.middleware("http")
async def request_id_middleware(request: Request, call_next):
    request_id = str(uuid.uuid4())
    request.state.request_id = request_id
    response = await call_next(request)
    response.headers["X-Request-ID"] = request_id
    return response
```

- `request_id = str(uuid.uuid4())`: Every request gets its own unique ID.
- `request.state.request_id = request_id`: Stored on the request object so route handlers and other middleware can access it.
- `response = await call_next(request)`: Calls the actual route handler. Everything before this line runs before the route; everything after runs after.
- `response.headers["X-Request-ID"] = request_id`: Client can reference it in bug reports.

**Why this matters**: In a microservices architecture, a single user action might hit 5 services. If you propagate the request ID across services, you can trace a single request through your entire system. This is the foundation of **distributed tracing**.

### The Three Pillars of Observability

- **Logs** (what happened): Structured JSON logs -> Datadog/Splunk/CloudWatch. Tell you the narrative of what your code did.
- **Metrics** (how much/how fast): Prometheus/StatsD -> Grafana dashboards. Numbers like request count, error rate, latency P50/P95/P99.
- **Traces** (the path of a request): OpenTelemetry -> Jaeger/Zipkin. Shows how a request flows through your system, with timing for each step.

**What to say**: "I think about observability in three layers: logs tell me what happened, metrics tell me if something is wrong, and traces tell me where the bottleneck is. For this API, I'd start with structured logging and basic metrics (request count, error rate, latency percentiles), then add tracing if we go multi-service."

## 7.10 Middleware & Cross-Cutting Concerns (Staff-Level)

### CORS (Cross-Origin Resource Sharing)

```python
from fastapi.middleware.cors import CORSMiddleware

app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],       # Which domains can call your API
    allow_credentials=True,    # Allow cookies/auth headers
    allow_methods=["*"],       # Which HTTP methods are allowed
    allow_headers=["*"],       # Which request headers are allowed
)
```

**What CORS is**: Browsers block JavaScript from making requests to a different domain than the one that served the page. If your frontend is at `app.example.com` and your API is at `api.example.com`, the browser blocks the request unless the API explicitly says "I allow requests from `app.example.com`."

- `allow_origins=["*"]`: Allows ANY domain. Fine for development, **dangerous in production**.
- Production version: `allow_origins=["https://app.example.com", "https://admin.example.com"]`
- `allow_credentials=True`: Allows the browser to send cookies and `Authorization` headers.

**What to say**: "I'm using a permissive CORS config for development. In production, I'd lock `allow_origins` to our specific frontend domains and restrict methods and headers to only what's needed."

### Rate Limiting

You don't need to implement this, but know the concepts:

- **Token bucket algorithm**: Each client gets a "bucket" of tokens (e.g., 100). Each request costs 1 token. Tokens refill at a fixed rate (e.g., 10/second). When the bucket is empty, requests get `429 Too Many Requests`.
- **Per-key vs per-IP**: API key-based is more accurate; IP-based is simpler but can block users behind shared NATs.
- **Implementation**: Use `slowapi` library for FastAPI, or handle at the load balancer/API gateway level.

**What to say**: "I'd implement rate limiting at the API gateway level in production, with per-API-key limits. For a simpler setup, `slowapi` integrates directly with FastAPI. The response should include `Retry-After` and `X-RateLimit-Remaining` headers so clients can back off gracefully."

## 7.11 Deployment & Operations (Staff-Level)

### Health vs Readiness

```python
@app.get("/health")
def health_check():
    return {"status": "ok"}

@app.get("/ready")
def readiness_check():
    return {"status": "ready"}
```

**Two different questions**:

- **`/health` (Liveness)**: "Is the process running and able to respond?" If this fails, the orchestrator (Kubernetes) kills and restarts the container. Should be lightweight -- no DB calls, no external checks.
- **`/ready` (Readiness)**: "Can this instance serve real traffic?" Checks dependencies -- database connection, cache connectivity, required external services. If this fails, the load balancer stops sending traffic to this instance but does NOT restart it.

**Why both?**: Imagine your database goes down. Health check still passes (the process is fine), but readiness fails (can't serve real requests). The load balancer routes traffic to other healthy instances while this one waits for the DB to come back.

**Production readiness check**:
```python
@app.get("/ready")
def readiness_check():
    checks = {}
    try:
        db.execute("SELECT 1")
        checks["database"] = "ok"
    except Exception:
        checks["database"] = "failed"
    try:
        redis.ping()
        checks["cache"] = "ok"
    except Exception:
        checks["cache"] = "failed"

    all_ok = all(v == "ok" for v in checks.values())
    status_code = 200 if all_ok else 503
    return JSONResponse(content={"checks": checks}, status_code=status_code)
```

### Docker & Process Management

**Docker**: "I'd containerize with a multi-stage build. First stage installs dependencies, second stage copies only what's needed into a slim image. I'd run as a non-root user for security, and pin my base image version for reproducibility."

**Process Management**: "Uvicorn is a great ASGI server for development, but in production I'd run it behind Gunicorn as a process manager with multiple Uvicorn workers: `gunicorn main:app -w 4 -k uvicorn.workers.UvicornWorker`. The number of workers depends on CPU cores -- a common starting point is `2 * cores + 1`."

### CI/CD Pipeline

Describe this flow:
1. Developer opens a PR
2. CI runs: lint (ruff/black), type checking (mypy), tests (pytest --cov), security scanning
3. All checks pass -> PR can be merged
4. Merge to main -> automated deploy to staging
5. Smoke tests pass on staging -> promote to production
6. Database migrations run before the new code deploys

**What to say**: "Tests run on every PR in CI. Deploys are automated -- merge to main deploys to staging, promote to production after smoke tests. Migrations run as a pre-deploy step so the schema is ready before the new code starts."

---

# SECTION 8: CODING IMPLEMENTATIONS WITH TESTS

> These are "copy into files" modules. You can use them as references or as targets to re-implement from scratch during drills.

## Testing Strategy & Philosophy

Before diving into the implementations, understand the testing philosophy that contextualizes the pytest tests throughout this section.

### The Three-Tier Testing Model

```
+--------------------------------------+
|        End-to-End Tests              |  Few -- slow, brittle, high confidence
|    (real server, real database)       |
+--------------------------------------+
|        Integration Tests             |  Many -- fast, reliable, high signal
|    (TestClient, mocked externals)    |  <-- FOCUS HERE for APIs
+--------------------------------------+
|          Unit Tests                  |  Many -- fastest, isolated
|    (pure functions, model validation)|
+--------------------------------------+
```

**Why integration tests are the sweet spot for APIs**: They test the full request/response cycle (routing, validation, serialization, error handling) without needing a running server or real database. The `TestClient` runs your app in-process, which makes tests fast and deterministic.

### Fixtures Explained

```python
@pytest.fixture(autouse=True)
def clean_db():
    reset_db()
    yield
    reset_db()
```

- `@pytest.fixture`: Marks this function as a reusable setup/teardown block that tests can request.
- `autouse=True`: This fixture runs automatically before EVERY test in this file, even if the test doesn't explicitly request it.
- `reset_db()`: Clears all data before the test runs -- ensures each test starts with a clean state.
- `yield`: Dividing line. Everything before `yield` is **setup**; everything after is **teardown** (runs even if the test fails).

```python
@pytest.fixture
def client():
    return TestClient(app)
```

- `TestClient(app)`: Creates an HTTP client that sends requests directly to your FastAPI app without starting a server. Under the hood, it uses `httpx` to make requests through FastAPI's full middleware and routing stack.

```python
@pytest.fixture
def sample_task(client):
    resp = client.post("/tasks/", json={
        "title": "Sample task",
        "description": "For testing",
        "priority": "high",
    })
    return resp.json()
```

- This fixture **depends on another fixture** (`client`). Pytest handles the dependency chain automatically.
- Fixtures compose: `def test_update(self, client, sample_task):` -- pytest creates the client, then uses it to create the sample task, then runs your test.

### Test Design Principles

```python
class TestCreateTask:
    def test_create_valid_task(self, client):
        resp = client.post("/tasks/", json={
            "title": "Write tests",
            "priority": "high",
        })
        assert resp.status_code == 201
        data = resp.json()
        assert data["title"] == "Write tests"
        assert data["priority"] == "high"
        assert data["completed"] is False
        assert "id" in data
```

**Why class-based grouping**: Organizing tests into classes by endpoint/feature makes test output readable:
```
TestCreateTask::test_create_valid_task PASSED
TestCreateTask::test_create_task_empty_title_returns_422 PASSED
TestGetTask::test_get_nonexistent_task_returns_404 PASSED
```

**Descriptive test names**: `test_create_task_empty_title_returns_422` tells you the input (empty title), the action (create), and the expected outcome (422). You can read the test name and understand the requirement without reading the test body.

### Mocking External Dependencies

```python
def _mock_client(fake_data=FAKE_TODOS):
    mock = MagicMock(spec=httpx.Client)
    mock_resp = MagicMock()
    mock_resp.json.return_value = fake_data
    mock_resp.raise_for_status.return_value = None
    mock.get.return_value = mock_resp
    return mock
```

- `MagicMock(spec=httpx.Client)`: Creates a fake object that looks like an `httpx.Client`. The `spec=` part means it will raise `AttributeError` if you try to call a method that doesn't exist on the real class.
- `mock_resp.json.return_value = fake_data`: When the code calls `response.json()`, it returns our fake data instead of making a real HTTP call.

```python
def test_fetch_todos(self, client):
    from main import app
    from external_routes import get_http_client

    app.dependency_overrides[get_http_client] = _mock_client

    resp = client.get("/external/todos?limit=2")
    assert resp.status_code == 200

    app.dependency_overrides.clear()
```

- `app.dependency_overrides[get_http_client] = _mock_client`: FastAPI's dependency injection override. This is why dependency injection matters -- without `Depends()`, you'd have to monkey-patch imports. With `Depends()`, testing is a one-liner.
- `app.dependency_overrides.clear()`: Reset overrides after the test so they don't leak.

**Testing failure modes**:

```python
def test_fetch_timeout_returns_504(self, client):
    mock = MagicMock(spec=httpx.Client)
    mock.get.side_effect = httpx.TimeoutException("timed out")

    app.dependency_overrides[get_http_client] = lambda: mock

    resp = client.get("/external/todos")
    assert resp.status_code == 504
```

This test proves that when the external API times out, your API returns `504` instead of crashing with `500`. Testing failure handling, not just happy paths, is what separates senior from mid-level.

### Coverage

```bash
pytest --cov=. --cov-report=term-missing -v
```

- `--cov=.`: Measure coverage for all Python files in the current directory.
- `--cov-report=term-missing`: Show which specific lines aren't covered.

**What to say**: "I'd enforce a coverage floor in CI -- typically 80-85%. But I care more about covering critical paths (error handling, edge cases) than hitting a number. 100% coverage with no edge case tests is worse than 80% with good negative testing."

---

## Repo Scaffold

### Suggested repo layout
```text
dbx-staff-backend-drills/
  pyproject.toml
  src/
    lru_cache.py
    token_bucket.py
    dedup_ttl.py
    consistent_hash.py
    async_fanout.py
    idempotency_store.py
    topk_stream.py
    sliding_window_limiter.py
  tests/
    test_lru_cache.py
    test_token_bucket.py
    test_dedup_ttl.py
    test_consistent_hash.py
    test_async_fanout.py
    test_idempotency_store.py
    test_topk_stream.py
    test_sliding_window_limiter.py
```

### `pyproject.toml`
```toml
[project]
name = "dbx-staff-backend-drills"
version = "0.1.0"
requires-python = ">=3.11"

[tool.pytest.ini_options]
testpaths = ["tests"]
addopts = "-q"
pythonpath = ["src"]
asyncio_mode = "auto"

[tool.ruff]
line-length = 100
```

### Install deps
```bash
pip install pytest pytest-asyncio ruff
```

---

## 8.1 LRU Cache

### `src/lru_cache.py`
```python
from __future__ import annotations
from dataclasses import dataclass

@dataclass
class _Node:
    k: int
    v: int
    prev: _Node | None = None
    nxt: _Node | None = None

class LRUCache:
    def __init__(self, capacity: int):
        if capacity <= 0:
            raise ValueError("capacity must be > 0")
        self.cap = capacity
        self.map: dict[int, _Node] = {}
        self.head = _Node(-1, -1)  # sentinel
        self.tail = _Node(-1, -1)  # sentinel
        self.head.nxt = self.tail
        self.tail.prev = self.head

    def _remove(self, node: _Node) -> None:
        p, n = node.prev, node.nxt
        assert p is not None and n is not None
        p.nxt = n
        n.prev = p

    def _insert_front(self, node: _Node) -> None:
        first = self.head.nxt
        assert first is not None
        node.prev = self.head
        node.nxt = first
        self.head.nxt = node
        first.prev = node

    def get(self, key: int) -> int:
        node = self.map.get(key)
        if node is None:
            return -1
        self._remove(node)
        self._insert_front(node)
        return node.v

    def put(self, key: int, value: int) -> None:
        if key in self.map:
            node = self.map[key]
            node.v = value
            self._remove(node)
            self._insert_front(node)
            return

        node = _Node(key, value)
        self.map[key] = node
        self._insert_front(node)

        if len(self.map) > self.cap:
            lru = self.tail.prev
            assert lru is not None and lru is not self.head
            self._remove(lru)
            self.map.pop(lru.k, None)
```

### `tests/test_lru_cache.py`
```python
from lru_cache import LRUCache
import pytest

def test_basic():
    c = LRUCache(2)
    c.put(1, 1)
    c.put(2, 2)
    assert c.get(1) == 1
    c.put(3, 3)            # evicts 2
    assert c.get(2) == -1
    c.put(4, 4)            # evicts 1
    assert c.get(1) == -1
    assert c.get(3) == 3
    assert c.get(4) == 4

def test_update_refreshes():
    c = LRUCache(2)
    c.put(1, 1)
    c.put(2, 2)
    c.put(1, 10)
    c.put(3, 3)            # should evict 2, not 1
    assert c.get(2) == -1
    assert c.get(1) == 10

def test_invalid_capacity():
    with pytest.raises(ValueError):
        LRUCache(0)
```

---

## 8.2 Token Bucket Limiter (per key, TTL cleanup)

### `src/token_bucket.py`
```python
from __future__ import annotations
from dataclasses import dataclass
import time
import threading

@dataclass
class _Bucket:
    tokens: float
    last: float

class TokenBucket:
    def __init__(self, rate_per_sec: float, capacity: float, ttl_sec: float = 600.0):
        assert rate_per_sec > 0 and capacity > 0 and ttl_sec > 0
        self.rate = rate_per_sec
        self.cap = capacity
        self.ttl = ttl_sec
        self._buckets: dict[str, _Bucket] = {}
        self._lock = threading.Lock()

    def _refill(self, b: _Bucket, now: float) -> None:
        elapsed = max(0.0, now - b.last)
        b.tokens = min(self.cap, b.tokens + elapsed * self.rate)
        b.last = now

    def allow(self, key: str, cost: float = 1.0, now: float | None = None) -> bool:
        if cost <= 0:
            return True
        now = time.monotonic() if now is None else now
        with self._lock:
            b = self._buckets.get(key)
            if b is None:
                b = _Bucket(tokens=self.cap, last=now)
                self._buckets[key] = b

            self._refill(b, now)
            if b.tokens >= cost:
                b.tokens -= cost
                return True
            return False

    def cleanup(self, now: float | None = None) -> None:
        now = time.monotonic() if now is None else now
        with self._lock:
            dead = [k for k, b in self._buckets.items() if now - b.last > self.ttl]
            for k in dead:
                self._buckets.pop(k, None)
```

### `tests/test_token_bucket.py`
```python
from token_bucket import TokenBucket

def test_allows_then_denies_then_refills():
    tb = TokenBucket(rate_per_sec=1.0, capacity=2.0)
    t0 = 100.0
    assert tb.allow("a", now=t0)
    assert tb.allow("a", now=t0)
    assert not tb.allow("a", now=t0)
    assert tb.allow("a", now=t0 + 1.0)
    assert not tb.allow("a", now=t0 + 1.0)

def test_cleanup():
    tb = TokenBucket(rate_per_sec=1.0, capacity=1.0, ttl_sec=10.0)
    t0 = 50.0
    assert tb.allow("a", now=t0)
    tb.cleanup(now=t0 + 11.0)
    assert tb.allow("a", now=t0 + 11.0)  # recreated
```

---

## 8.3 Dedup with TTL (dict + heap, stale entry guard)

### `src/dedup_ttl.py`
```python
from __future__ import annotations
import heapq
import time

class DedupTTL:
    """
    Records seen IDs for ttl_sec. O(log n) per insert due to heap cleanup.
    """
    def __init__(self, ttl_sec: float):
        assert ttl_sec > 0
        self.ttl = ttl_sec
        self._seen: dict[str, float] = {}  # key -> expires_at
        self._heap: list[tuple[float, str]] = []  # (expires_at, key)

    def _evict(self, now: float) -> None:
        while self._heap and self._heap[0][0] <= now:
            exp, key = heapq.heappop(self._heap)
            if self._seen.get(key) == exp:  # stale entry guard
                del self._seen[key]

    def add_if_new(self, key: str, now: float | None = None) -> bool:
        now = time.monotonic() if now is None else now
        self._evict(now)
        if key in self._seen:
            return False
        exp = now + self.ttl
        self._seen[key] = exp
        heapq.heappush(self._heap, (exp, key))
        return True
```

### `tests/test_dedup_ttl.py`
```python
from dedup_ttl import DedupTTL

def test_dedup_expires():
    d = DedupTTL(ttl_sec=10.0)
    t0 = 100.0
    assert d.add_if_new("x", now=t0) is True
    assert d.add_if_new("x", now=t0 + 1.0) is False
    assert d.add_if_new("x", now=t0 + 10.0) is True  # expired
```

---

## 8.4 Consistent Hash Ring (routing primitive)

### `src/consistent_hash.py`
```python
from __future__ import annotations
import bisect
import hashlib

class ConsistentHashRing:
    def __init__(self, replicas: int = 100):
        self.replicas = replicas
        self._keys: list[int] = []
        self._nodes: list[str] = []

    @staticmethod
    def _h(x: str) -> int:
        d = hashlib.sha256(x.encode("utf-8")).digest()
        return int.from_bytes(d[:8], "big", signed=False)

    def add_node(self, node: str) -> None:
        for i in range(self.replicas):
            k = self._h(f"{node}#{i}")
            idx = bisect.bisect_left(self._keys, k)
            self._keys.insert(idx, k)
            self._nodes.insert(idx, node)

    def remove_node(self, node: str) -> None:
        keep_keys = []
        keep_nodes = []
        for k, n in zip(self._keys, self._nodes):
            if n != node:
                keep_keys.append(k)
                keep_nodes.append(n)
        self._keys, self._nodes = keep_keys, keep_nodes

    def get_node(self, key: str) -> str:
        if not self._keys:
            raise ValueError("empty ring")
        hk = self._h(key)
        idx = bisect.bisect_left(self._keys, hk)
        if idx == len(self._keys):
            idx = 0
        return self._nodes[idx]
```

### `tests/test_consistent_hash.py`
```python
from consistent_hash import ConsistentHashRing
import pytest

def test_ring_nonempty():
    r = ConsistentHashRing(replicas=10)
    r.add_node("a")
    r.add_node("b")
    n = r.get_node("k1")
    assert n in ("a", "b")

def test_empty_ring():
    r = ConsistentHashRing()
    with pytest.raises(ValueError):
        r.get_node("k")
```

---

## 8.5 Async Fanout with Concurrency Limits + Timeouts

### `src/async_fanout.py`
```python
from __future__ import annotations

import asyncio
from typing import Awaitable, Callable, Iterable, TypeVar

T = TypeVar("T")

async def fanout_limit(
    calls: Iterable[Callable[[], Awaitable[T]]],
    *,
    concurrency: int,
    timeout_sec: float,
) -> list[T | Exception]:
    """
    - Stable result order == input order
    - Per-call timeout budget
    - Exceptions returned in-slot
    """
    if concurrency <= 0:
        raise ValueError("concurrency must be > 0")
    if timeout_sec <= 0:
        raise ValueError("timeout_sec must be > 0")

    sem = asyncio.Semaphore(concurrency)

    async def run_one(fn: Callable[[], Awaitable[T]]) -> T | Exception:
        async with sem:
            try:
                async with asyncio.timeout(timeout_sec):
                    return await fn()
            except Exception as e:
                return e

    tasks = [asyncio.create_task(run_one(fn)) for fn in calls]
    return await asyncio.gather(*tasks)
```

### `tests/test_async_fanout.py`
```python
import asyncio
import pytest
from async_fanout import fanout_limit

@pytest.mark.asyncio
async def test_timeout_and_success():
    async def ok():
        await asyncio.sleep(0.01)
        return 1

    async def slow():
        await asyncio.sleep(0.2)
        return 2

    res = await fanout_limit([ok, slow], concurrency=2, timeout_sec=0.05)
    assert res[0] == 1
    assert isinstance(res[1], Exception)

@pytest.mark.asyncio
async def test_concurrency_is_limited():
    active = 0
    max_active = 0
    lock = asyncio.Lock()

    async def work():
        nonlocal active, max_active
        async with lock:
            active += 1
            max_active = max(max_active, active)
        await asyncio.sleep(0.05)
        async with lock:
            active -= 1
        return 1

    calls = [work for _ in range(10)]
    res = await fanout_limit(calls, concurrency=3, timeout_sec=1.0)
    assert all(x == 1 for x in res)
    assert max_active <= 3
```

---

## 8.6 Idempotency Store

### `src/idempotency_store.py`
```python
from __future__ import annotations
from dataclasses import dataclass
import time

@dataclass(frozen=True)
class IdemResult:
    value: str
    created_at: float

class InMemoryIdempotencyStore:
    """
    Stand-in for a DB table with UNIQUE(tenant_id, idem_key).
    """
    def __init__(self, ttl_sec: float = 3600.0):
        self.ttl = ttl_sec
        self._data: dict[tuple[str, str], IdemResult] = {}

    def get_or_put(self, tenant_id: str, idem_key: str, compute) -> str:
        now = time.monotonic()
        k = (tenant_id, idem_key)
        r = self._data.get(k)
        if r and now - r.created_at <= self.ttl:
            return r.value
        v = compute()
        self._data[k] = IdemResult(value=v, created_at=now)
        return v
```

### `tests/test_idempotency_store.py`
```python
from idempotency_store import InMemoryIdempotencyStore

def test_idempotent():
    s = InMemoryIdempotencyStore()
    calls = {"n": 0}
    def compute():
        calls["n"] += 1
        return "created"

    assert s.get_or_put("t1", "k1", compute) == "created"
    assert s.get_or_put("t1", "k1", compute) == "created"
    assert calls["n"] == 1
```

---

## 8.7 Top-K Streaming

### `src/topk_stream.py`
```python
from __future__ import annotations
import heapq
from typing import Iterable

def topk(nums: Iterable[int], k: int) -> list[int]:
    if k <= 0:
        return []
    heap: list[int] = []
    for x in nums:
        if len(heap) < k:
            heapq.heappush(heap, x)
        else:
            if x > heap[0]:
                heapq.heapreplace(heap, x)
    return sorted(heap, reverse=True)
```

### `tests/test_topk_stream.py`
```python
from topk_stream import topk

def test_topk():
    assert topk([5, 1, 3, 10, 2], 3) == [10, 5, 3]
    assert topk([], 3) == []
    assert topk([1, 2], 0) == []
```

---

## 8.8 Sliding Window Limiter

### `src/sliding_window_limiter.py`
```python
from __future__ import annotations
from collections import deque
import time

class SlidingWindowLimiter:
    """
    Allows up to limit events in the last window_sec.
    """
    def __init__(self, limit: int, window_sec: float):
        assert limit > 0 and window_sec > 0
        self.limit = limit
        self.window = window_sec
        self.events: dict[str, deque[float]] = {}

    def allow(self, key: str, now: float | None = None) -> bool:
        now = time.monotonic() if now is None else now
        q = self.events.setdefault(key, deque())
        cutoff = now - self.window
        while q and q[0] <= cutoff:
            q.popleft()
        if len(q) < self.limit:
            q.append(now)
            return True
        return False
```

### `tests/test_sliding_window_limiter.py`
```python
from sliding_window_limiter import SlidingWindowLimiter

def test_window():
    l = SlidingWindowLimiter(limit=2, window_sec=10)
    t0 = 100.0
    assert l.allow("a", now=t0)
    assert l.allow("a", now=t0 + 1)
    assert not l.allow("a", now=t0 + 2)
    assert l.allow("a", now=t0 + 11)  # first event expired
```

---

# SECTION 9: SPARK/DELTA HANDS-ON LABS

## Setup (local PySpark + Delta)
```bash
python -m venv .venv
source .venv/bin/activate
pip install "pyspark==3.5.1" "delta-spark==3.2.0" pandas pyarrow
```

## Lab 0 -- Delta Sanity Check
```python
from pyspark.sql import SparkSession
from delta import configure_spark_with_delta_pip
import shutil, os

builder = (SparkSession.builder
    .appName("delta-local")
    .master("local[*]")
    .config("spark.sql.extensions", "io.delta.sql.DeltaSparkSessionExtension")
    .config("spark.sql.catalog.spark_catalog", "org.apache.spark.sql.delta.catalog.DeltaCatalog"))

spark = configure_spark_with_delta_pip(builder).getOrCreate()

path = "/tmp/delta_demo"
if os.path.exists(path): shutil.rmtree(path)

df = spark.createDataFrame([(1, "a"), (2, "b")], ["id", "val"])
df.write.format("delta").save(path)
spark.read.format("delta").load(path).show()
spark.stop()
```

## Lab 1 -- Create/Append/Time Travel
```python
from pyspark.sql import SparkSession
from delta import configure_spark_with_delta_pip
import shutil, os

builder = (SparkSession.builder.master("local[*]").appName("lab1")
    .config("spark.sql.extensions","io.delta.sql.DeltaSparkSessionExtension")
    .config("spark.sql.catalog.spark_catalog","org.apache.spark.sql.delta.catalog.DeltaCatalog"))
spark = configure_spark_with_delta_pip(builder).getOrCreate()

path = "/tmp/lab1_delta"
if os.path.exists(path): shutil.rmtree(path)

spark.createDataFrame([(1,"a"),(2,"b")],["id","v"]).write.format("delta").save(path)
spark.createDataFrame([(3,"c")],["id","v"]).write.format("delta").mode("append").save(path)

spark.read.format("delta").load(path).show()
spark.read.format("delta").option("versionAsOf", 0).load(path).show()

spark.stop()
```

What you should be able to explain after:
- Each write creates a new **version** (log entry).
- Time travel reads an older snapshot.

## Lab 2 -- Small Files Simulation + Compaction Tactic
```python
# write many small files
df = spark.range(0, 10000).withColumnRenamed("id", "x")
df.repartition(200).write.format("delta").mode("overwrite").save("/tmp/lab2_delta_small")

# fewer larger files
df.repartition(8).write.format("delta").mode("overwrite").save("/tmp/lab2_delta_compact")
```

Explain:
- More files -> more metadata + more tasks.
- Compaction (Databricks has OPTIMIZE; locally you simulate by repartitioning before write).

## Lab 3 -- MERGE (Idempotent Upsert)
```python
from delta.tables import DeltaTable
import shutil, os

path = "/tmp/lab3_delta"
if os.path.exists(path): shutil.rmtree(path)

base = spark.createDataFrame([(1,"a"),(2,"b")],["id","v"])
base.write.format("delta").save(path)

updates = spark.createDataFrame([(2,"bb"),(3,"c")],["id","v"])

dt = DeltaTable.forPath(spark, path)
(dt.alias("t")
 .merge(updates.alias("s"), "t.id = s.id")
 .whenMatchedUpdate(set={"v": "s.v"})
 .whenNotMatchedInsert(values={"id": "s.id", "v": "s.v"})
 .execute())

spark.read.format("delta").load(path).orderBy("id").show()
```

Explain:
- Why MERGE supports idempotent "apply update once" patterns.

## Lab 4 -- Structured Streaming to Delta + Checkpoint Restart
```python
from pyspark.sql import functions as F
import shutil, os, time

out = "/tmp/lab4_stream_out"
chk = "/tmp/lab4_stream_chk"
for p in [out, chk]:
    if os.path.exists(p): shutil.rmtree(p)

rate_df = spark.readStream.format("rate").option("rowsPerSecond", 5).load()
q = (rate_df
     .withColumn("tenant_id", F.lit("t1"))
     .writeStream.format("delta")
     .outputMode("append")
     .option("checkpointLocation", chk)
     .start(out))

time.sleep(10)
q.stop()

q2 = (spark.readStream.format("rate").option("rowsPerSecond", 5).load()
      .withColumn("tenant_id", F.lit("t1"))
      .writeStream.format("delta")
      .outputMode("append")
      .option("checkpointLocation", chk)
      .start(out))
time.sleep(5)
q2.stop()

print(spark.read.format("delta").load(out).count())
```

Explain in interview:
- Checkpoint tracks progress; on restart it continues.
- Exactly-once *effect* requires idempotent sink semantics.

## Lab 5 -- Vector Search Pipeline Skeleton (Delta -> Derived Table)

- Create `docs_delta(tenant_id, doc_id, text, updated_at)`
- Create derived `embeddings_delta(tenant_id, doc_id, text_hash, feat_len, updated_at)` using MERGE

```python
from pyspark.sql import functions as F

docs = spark.createDataFrame(
    [(1, "hello world"), (2, "databricks delta")],
    ["doc_id", "text"]
)

# write docs delta
docs.write.format("delta").mode("overwrite").save("/tmp/docs_delta")

# derived computation (toy "embedding length")
src = spark.read.format("delta").load("/tmp/docs_delta")
features = src.select(
    "doc_id",
    F.length("text").alias("feat_len"),
    F.sha2("text", 256).alias("text_hash")
)

# For idempotency: you want deterministic keys (doc_id) and deterministic output.
features.write.format("delta").mode("overwrite").save("/tmp/doc_features_delta")
```

Key "Staff" talking points:
- stable key `(tenant_id, doc_id)`
- deterministic derived features to ensure idempotency
- use `text_hash` to avoid unnecessary recompute
- index versioning + atomic promotion
- "overwrite" is not always safe at scale; prefer **MERGE** keyed by `doc_id`.
- For streaming, you need checkpointing + idempotent sink semantics.
- Define correctness: "no duplicate derived rows per doc_id".

---

# SECTION 10: BEHAVIORAL

## 10.1 Prepare 6-8 STAR Stories

### Story Categories (cover all of these)

**1. Technical Complexity** -- "Most complex system you've built"
- Scale, novelty, trade-offs you navigated
- How you decomposed the problem
- What you'd do differently now

**2. Technical Disagreement** -- "Strong disagreement with a colleague"
- Your position vs theirs
- How you resolved it (data > opinions)
- What the outcome was

**3. Refactoring** -- "Refactored critical messy code without breaking anything"
- Your strategy (strangler fig? big bang? incremental?)
- Testing approach (characterization tests, integration tests)
- How you gained confidence to ship

**4. Debugging** -- "Hardest production incident"
- Symptoms -> hypothesis -> investigation -> root cause -> fix
- What monitoring/prevention you added after

**5. Influence** -- "Drove adoption of a new technology"
- How you identified the need
- POC, metrics, stakeholder buy-in
- Scaling from prototype to org-wide

**6. Failure** -- "Project that didn't go as planned"
- What went wrong, your role in it
- What you learned, what changed
- Shows maturity and growth mindset

**7. Customer Impact** -- "Turned technical work into business value"
- Connect your engineering to measurable outcomes
- Especially important for Databricks (they think in customer impact)

**8. Mentorship** -- "How you've grown other engineers"
- Code review philosophy, design review leadership
- Scaling yourself through others (staff-level signal)

## 10.2 "Why Databricks?" Framework

**Company**: Pre-IPO rocket ship ($62B valuation, 60% YoY growth, 10K+ enterprise customers). One of the defining data + AI companies of this generation.

**Product**: Lakehouse paradigm genuinely changed the industry. Open-source foundations (Delta Lake, MLflow, Spark) with world-class commercial innovation (Photon, Unity Catalog, Mosaic AI). You'd be building infrastructure used by most Fortune 500 companies.

**Personal**: "I've spent [X] years working on [distributed systems / data infrastructure / query engines / ...], and Databricks is the company defining the future of this space. I want to work on problems at this scale with this caliber of team."

## 10.3 Behavioral/Leadership Story Bank (AWS -> Databricks Translation)

Prepare 3 stories. Each should have **metrics** and a **clear decision tradeoff**.

### Story 1 -- Reliability / Incident Prevention (infra mindset)
- Symptom and customer impact
- Immediate mitigation
- Root cause (technical + process)
- Long-term fix (guardrails, rate limits, rollback automation)
- Measured outcomes (reduced incidents, lowered page rate, improved availability)

### Story 2 -- Latency / Performance
- p99 regression diagnosis method (tracing, bottleneck identification)
- Fix (caching, indexing, concurrency limiting, request shaping)
- Outcome (p99 improvement; cost reduction)

### Story 3 -- Cross-team Influence (Staff signal)
- Multiple teams with conflicting requirements
- You authored design doc, aligned on API contract / migration plan
- Staged rollout with metrics-based rollback
- Outcome: reduced toil, enabled new product capability

**Format to memorize:** Context -> Problem -> Constraints -> Options -> Decision -> Rollout -> Results -> Learnings

## 10.4 Staff-Level Behavioral Expectations

At staff level they assess:
- Influence without authority
- Driving large ambiguous projects
- Mentoring seniors
- Architectural decisions
- Handling disagreement
- Raising engineering bar

Prepare stories using STAR but elevate to:
- Org-wide impact
- Technical strategy
- Multi-quarter planning
- Preventing outages
- Scaling systems 10x

## 10.5 Design Docs (you should be able to produce quickly)

A Staff engineer is expected to write and socialize docs like:
- Problem statement + goals/non-goals
- Proposed architecture
- Data model
- API changes
- Rollout plan + backout plan
- Risks + mitigations
- Alternatives considered and why rejected
- Metrics for success

### Example: "Alternatives considered"
- **Option A:** synchronous orchestration in API service
  - Pros: simpler flow
  - Cons: couples latency/reliability to downstream; harder retries; risk of timeouts
- **Option B:** async controller with queue + state machine (**chosen**)
  - Pros: resilient; retries and idempotency easier; better isolation
  - Cons: more components; eventual consistency in UI

---

# SECTION 11: STUDY PLANS & RESOURCES

## 11.1 Comprehensive 4-Week Study Plan

### Week 1: DSA Foundations (Build Speed)

| Day | Topic | Activities | Target | Hours |
|-----|-------|-----------|--------|-------|
| **Mon** | Graphs: BFS/DFS | LC 200, 695*, 733, 994, 542. Review BFS/DFS templates. | 5 problems | 4 |
| **Tue** | Graphs: Shortest Path | LC 743, 787, 1091. Dijkstra + modified variants. | 3 problems | 3 |
| **Wed** | Graphs: Topo Sort + Union-Find | LC 207, 210, 323, 261, 684. Review Union-Find template. | 5 problems | 4 |
| **Thu** | Binary Search: All Patterns | LC 33*, 34, 74, 153, 875, 1011. Standard + rotated + on-answer. | 6 problems | 4 |
| **Fri** | Sliding Window + Two Pointer | LC 3, 76, 438*, 567, 424. Fixed + variable window. | 5 problems | 3 |
| **Sat** | Timed Practice: Simulate OA | 4 problems in 70 min. Repeat 2x with different sets. Use LC contest format. | 8 problems | 3 |
| **Sun** | Review + Fill Gaps | Re-solve any problem you couldn't complete. Write pattern cheat sheet. | Review | 2 |

*\* = confirmed Databricks question*

### Week 2: DSA Advanced + Concurrency Intro

| Day | Topic | Activities | Target | Hours |
|-----|-------|-----------|--------|-------|
| **Mon** | DP: 1D patterns | LC 198*, 213*, 337, 300, 322, 139. House Robber series + LIS + Coin Change. | 6 problems | 4 |
| **Tue** | DP: 2D patterns + intervals | LC 72, 1143, 62, 56, 435. Edit distance, LCS, merge intervals. | 5 problems | 4 |
| **Wed** | Trees + Heaps | LC 297, 236, 105, 23, 347, 295. Serialize tree, LCA, merge K lists, median. | 6 problems | 4 |
| **Thu** | Design/Simulation | LC 146*, 348*, 981*, 1146*, 380. LRU, TicTacToe, TimeMap, SnapshotArray. | 5 problems | 4 |
| **Fri** | Concurrency: Fundamentals | Study all threading primitives. Implement BoundedBlockingQueue from scratch. | 1 implementation | 3 |
| **Sat** | Concurrency: Classic Problems | Implement ReadWriteLock, Producer-Consumer. Solve LC 1114, 1115. | 2 impl + 2 LC | 4 |
| **Sun** | Concurrency: Advanced | Implement ConcurrentLogger, TokenBucketRateLimiter. Solve LC 1117. | 2 impl + 1 LC | 3 |

### Week 3: System Design + Domain + Concurrency Deep

| Day | Topic | Activities | Target | Hours |
|-----|-------|-----------|--------|-------|
| **Mon** | Concurrency: Remaining | Thread-safe LRU, Dining Philosophers (LC 1226). Review all concurrency concepts. | 1 impl + 1 LC | 3 |
| **Tue** | Distributed Systems Foundations | Study: CAP theorem, consistency models (linearizability, snapshot isolation, eventual). Partitioning (hash, range). Replication (leader-follower, multi-leader, leaderless). | Notes | 3 |
| **Wed** | System Design: Transaction Log | Design Delta Lake _delta_log from scratch. Draw diagrams. Write pseudocode for read/write paths. | 1 full design | 4 |
| **Thu** | System Design: Query Engine | Design Spark SQL. Cover Catalyst optimizer, join strategies, AQE, shuffle, fault tolerance. | 1 full design | 4 |
| **Fri** | System Design: Streaming Pipeline | Design CDC pipeline (Postgres -> Delta Lake). Cover exactly-once, late data, schema evolution. | 1 full design | 3 |
| **Sat** | Databricks Domain: Delta Lake | Read Delta Lake VLDB paper. Practice MERGE, time travel, OPTIMIZE in Community Edition. | Paper + hands-on | 4 |
| **Sun** | Databricks Domain: Platform | Study Unity Catalog, Photon, DLT, AQE, Liquid Clustering. Read 5 Databricks Engineering Blog posts. | Notes | 3 |

### Week 4: Mock Interviews + Polish

| Day | Topic | Activities | Target | Hours |
|-----|-------|-----------|--------|-------|
| **Mon** | Mock: Coding Round 1 | 60-min timed coding mock. 1 medium + 1 hard with follow-ups. Debrief. | 1 mock | 2 |
| **Tue** | Mock: Coding Round 2 | Different topic. Practice explaining approach before coding. | 1 mock | 2 |
| **Wed** | Mock: Concurrency Round | 60-min mock. Implement a concurrent system from scratch. Practice concurrency vocab. | 1 mock | 2 |
| **Thu** | Mock: System Design | 60-min mock via Google Docs (not whiteboard). Practice text-based diagrams. | 1 mock | 2 |
| **Fri** | Behavioral Prep | Write all 6-8 STAR stories. Practice 3-min delivery aloud. Prepare "Why Databricks?" | Stories | 3 |
| **Sat** | Full Mock Onsite | Simulate 3 back-to-back rounds (coding + concurrency + system design). 3-hour marathon. | Full mock | 4 |
| **Sun** | Final Review + Rest | Review weak spots. Reread key blog posts. Get good sleep. Trust your prep. | -- | 1 |

## 11.2 14-Day Micro-Drill Plan (Coding Focus)

**Daily core:** 60 minutes timed coding + tests (then optional stretch)

### Rules (repeat daily)
- 0-5 min: clarify + list 5 tests (as comments)
- 5-35 min: implement
- 35-50 min: run tests and fix
- 50-60 min: explain complexity + one production follow-up

### Day-by-day
1. LRU cache (O(1), dict + DLL)
2. Token bucket rate limiter (burst/refill, TTL cleanup)
3. Top-K streaming (min-heap)
4. Dedup with TTL (dict + heap, stale entry guard)
5. Consistent hashing ring (bisect + wrap)
6. Async fanout (semaphore + per-call timeout, stable order)
7. Sliding window limiter (deque)
8. TTL + LRU cache (expiration + eviction)
9. Meeting rooms / scheduling (heap of end times)
10. Idempotency store (get-or-create semantics; TTL; in-progress discussion)
11. Rendezvous hashing (max hash score routing; simpler than ring)
12. Retry with deadline budget (backoff + jitter; fatal vs retriable)
13. Combined quota enforcer (tokens + inflight)
14. Full mock (random pick; solve cleanly in 60 min)

**Staff-level finishing move (keep it short):**
At the end of any coding solution, add **one** sentence about productionization:
- "In production I'd enforce deadlines end-to-end, emit per-tenant metrics, and bound memory via TTL cleanup."

## 11.3 Final 7-Day Polish Checklist (Before Interviews)

### Coding
- Re-solve the 5 highest-ROI problems from scratch under 45 minutes:
  - LRU
  - token bucket
  - dedup TTL
  - async fanout
  - consistent hashing or rendezvous hashing
- Make sure every solution includes:
  - tests for boundary conditions
  - complexity statement
  - one production follow-up line

### System design
- Do 3 mocks:
  - AI Gateway (twice)
  - Vector Search (once)
- Practice the "what breaks at 10x scale?" section (common Staff follow-up)

### Spark/Delta
- Run Labs 1-4 end-to-end once without notes
- Do Q&A prompts 1-20 at least once

### Behavioral
- Finalize 3 stories with numbers and crisp tradeoffs
- Prepare one "hard disagreement" story (how you resolved it with data)

## 11.4 30/60/90 Day New Hire Plan (Staff-style)

### 0-30 days
- Learn domain, oncall, existing architecture and SLIs
- Find top reliability pain points via incidents + dashboards
- Deliver a small but meaningful improvement (e.g., new metric, safer retry policy, a cache fix)

### 31-60 days
- Own a service area end-to-end
- Produce a Staff-level design doc for a medium initiative
- Improve operational maturity (alerts, runbooks, SLO review)

### 61-90 days
- Lead a cross-team project (migration, performance overhaul, correctness fix)
- Establish long-term roadmap and success metrics
- Mentor others, raise review standards, reduce operational load

## 11.5 Curated LeetCode Problem Set (55 Problems)

### Tier 1: Must-Solve (Confirmed + Very Likely) -- 15 problems
| # | Problem | Topic | Diff |
|---|---------|-------|------|
| 198 | House Robber | DP | M |
| 213 | House Robber II | DP | M |
| 695 | Max Area of Island | Graph | M |
| 981 | Time Based Key-Value Store | Design/BS | M |
| 1146 | Snapshot Array | Design/BS | M |
| 438 | Find All Anagrams in String | Sliding Window | M |
| 348 | Design Tic-Tac-Toe | Design | M |
| 146 | LRU Cache | Design | M |
| 33 | Search in Rotated Sorted Array | Binary Search | M |
| 1114 | Print in Order | Concurrency | E |
| 1115 | Print FooBar Alternately | Concurrency | M |
| 1188 | Design Bounded Blocking Queue | Concurrency | M |
| 1226 | Dining Philosophers | Concurrency | M |
| 1117 | Building H2O | Concurrency | M |
| 1195 | Fizz Buzz Multithreaded | Concurrency | M |

### Tier 2: High-Value Practice -- 20 problems
| # | Problem | Topic | Diff |
|---|---------|-------|------|
| 200 | Number of Islands | Graph | M |
| 207 | Course Schedule | Topo Sort | M |
| 210 | Course Schedule II | Topo Sort | M |
| 743 | Network Delay Time | Dijkstra | M |
| 787 | Cheapest Flights K Stops | Graph | M |
| 323 | Connected Components | Union-Find | M |
| 1011 | Capacity to Ship Packages | BS on Answer | M |
| 875 | Koko Eating Bananas | BS on Answer | M |
| 3 | Longest Substring No Repeating | Sliding Window | M |
| 76 | Minimum Window Substring | Sliding Window | H |
| 300 | Longest Increasing Subsequence | DP | M |
| 72 | Edit Distance | DP | M |
| 322 | Coin Change | DP | M |
| 56 | Merge Intervals | Intervals | M |
| 23 | Merge K Sorted Lists | Heap | H |
| 347 | Top K Frequent Elements | Heap | M |
| 295 | Find Median from Data Stream | Heap | H |
| 297 | Serialize and Deserialize Tree | Tree | H |
| 236 | Lowest Common Ancestor | Tree | M |
| 380 | Insert Delete GetRandom O(1) | Design | M |

### Tier 3: Challenge Set -- 20 problems
| # | Problem | Topic | Diff |
|---|---------|-------|------|
| 337 | House Robber III | DP/Tree | M |
| 139 | Word Break | DP | M |
| 1143 | Longest Common Subsequence | DP | M |
| 460 | LFU Cache | Design | H |
| 1032 | Stream of Characters | Trie | H |
| 261 | Graph Valid Tree | Union-Find | M |
| 684 | Redundant Connection | Union-Find | M |
| 785 | Is Graph Bipartite | Graph | M |
| 1192 | Critical Connections | Tarjan's | H |
| 127 | Word Ladder | BFS | H |
| 153 | Find Min in Rotated Array | BS | M |
| 240 | Search a 2D Matrix II | BS | M |
| 410 | Split Array Largest Sum | BS on Answer | H |
| 105 | Construct Tree from Preorder+Inorder | Tree | M |
| 124 | Binary Tree Max Path Sum | Tree | H |
| 42 | Trapping Rain Water | Stack/TP | H |
| 239 | Sliding Window Maximum | Deque | H |
| 721 | Accounts Merge | Union-Find | M |
| 1116 | Print Zero Even Odd | Concurrency | M |
| 1242 | Web Crawler Multithreaded | Concurrency | M |

## 11.6 Essential Reading List

### Must-Read (Before Interview)
1. **Delta Lake VLDB Paper** -- core of system design prep
2. **Lakehouse Paper** -- "Lakehouse: A New Generation of Open Platforms"
3. **DDIA** (Kleppmann) Chapters 5-9 -- distributed systems bible
4. **Databricks Engineering Blog** -- last 10 posts (inspire interview questions)
5. **Java Concurrency in Practice** (Goetz) Ch 1-8 -- if using Java

### Should-Read (If Time Permits)
6. Spark: The Definitive Guide (joins, shuffles, memory, Catalyst chapters)
7. Photon engine blog post on Databricks Engineering Blog
8. AQE deep dive blog post
9. Unity Catalog documentation
10. Designing Data-Intensive Applications (full book)
11. Google SRE Book -- SLOs, error budgets, incident response
12. "Raft" paper (high-level understanding)
13. vLLM paper / PagedAttention (state-of-art LLM serving)
14. Ray Serve architecture (competitor/inspiration)

### Hands-On Resources
- **Databricks Community Edition** (free) -- practice Spark, Delta Lake, DLT
- **CoderPad sandbox** -- practice in the same environment as the phone screen
- **Google Docs** -- practice drawing system design diagrams in plain text (not Excalidraw)
- **LeetCode Premium** -- Databricks-tagged problems, company frequency sorting

## 11.7 5-Day Staff-Level Practice Methodology

A focused methodology for internalizing staff-level backend engineering patterns (Python/FastAPI focus). Use this as a complement to the 4-week and 14-day plans above.

1. **Day 1**: Read the staff-level engineering sections (7.6-7.11) end to end. Run any practice project. Read every log line.
2. **Day 2**: Delete the code and rebuild from memory. Time yourself.
3. **Day 3**: Do 2 drills under time pressure (30-45 min each). Practice explaining your decisions out loud.
4. **Day 4**: Do a full mock -- build the entire project from scratch in 90 min while narrating your decisions to an imaginary interviewer.
5. **Day before**: Review the cheat sheet and design question answers (Section 4.10). Get a good night's sleep.

The single biggest differentiator at senior/staff level: **you explain why, not just how**. Every design choice should come with a tradeoff you can articulate.
