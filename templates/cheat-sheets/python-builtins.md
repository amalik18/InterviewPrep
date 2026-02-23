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
