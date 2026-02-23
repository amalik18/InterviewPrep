# Arrays & Strings

## Key Concepts

- Arrays are contiguous memory — O(1) access by index, O(n) insert/delete
- Strings are immutable in Python/Java/Go — building char-by-char is O(n²), use a list/builder
- Most array problems reduce to one of the patterns below

## Complexity Reference

| Operation | Time | Space |
|-----------|------|-------|
| Access by index | O(1) | — |
| Append to end | O(1) amortized | — |
| Insert/delete at index | O(n) | — |
| Search (unsorted) | O(n) | — |
| Search (sorted) | O(log n) | — |
| Slicing | O(k) | O(k) |
| Sort | O(n log n) | O(n) |

---

## Common Patterns

### 1. Two Pointers

**When to use:** Sorted arrays, palindromes, pair-finding, partitioning.

**Template:**
```python
i, j = 0, len(arr) - 1
while i < j:
    # process arr[i] and arr[j]
    arr[i], arr[j] = arr[j], arr[i]
    i += 1
    j -= 1
```

**Three variants:**

| Variant | Condition | Use Case |
|---------|-----------|----------|
| Converging | `i < j` | Reverse string, two sum (sorted), container with most water |
| Same direction | `fast < len` | Remove duplicates, move zeroes, cycle detection |
| Diverging | `i >= 0 and j < len` | Expand around center for palindromes |

**Key rule:** For converging pointers, always use `i < j`, never `i != j` — pointers can skip past each other with even-length inputs.

**Complexity:** O(n) time, O(1) space.

**Interview tip (Container With Most Water):** Always move the pointer pointing to the shorter line. "Moving the shorter pointer is the only move that could possibly improve the result" — that's the greedy proof.

---

### 2. Frequency Counting

**When to use:** Anagrams, duplicates, character matching, "most/least frequent."

**Template:**
```python
# Build frequency map
freq = {}
for c in s:
    freq[c] = freq.get(c, 0) + 1

# Or one-liner
from collections import Counter
freq = Counter(s)
```

**Build up / tear down technique** (single-map anagram check):
```python
def is_anagram(s, t):
    if len(s) != len(t):
        return False
    count = {}
    for c in s:
        count[c] = count.get(c, 0) + 1
    for c in t:
        count[c] = count.get(c, 0) - 1
        if count[c] < 0:
            return False
    return True
```

**Grouping by frequency key** (Group Anagrams):
```python
from collections import defaultdict

def group_anagrams(strs):
    groups = defaultdict(list)
    for word in strs:
        key = ''.join(sorted(word))
        groups[key].append(word)
    return list(groups.values())
```

**Complexity:** O(n) time for counting, O(n) space. Group anagrams: O(n * k log k) where k = word length.

**Pitfall:** `dict.get(key, []) + [item]` creates a new list every time — O(n²). Use `defaultdict(list)` with `.append()` instead.

---

### 3. Prefix Sums

**When to use:** Range sum queries, "how many subarrays sum to k?", any time you're recalculating sums in a loop.

**Template (build prefix array):**
```python
prefix = [0] * (len(arr) + 1)
for i in range(len(arr)):
    prefix[i + 1] = prefix[i] + arr[i]

# Sum from index i to j inclusive:
range_sum = prefix[j + 1] - prefix[i]
```

**Prefix sum + hash map** (Subarray Sum Equals K):
```python
def subarray_sum_k(nums, k):
    seen = {0: 1}  # CRITICAL — accounts for subarrays starting at index 0
    count = 0
    prefix = 0
    for num in nums:
        prefix += num
        count += seen.get(prefix - k, 0)  # lookup BEFORE store
        seen[prefix] = seen.get(prefix, 0) + 1
    return count
```

**Key insight:** `prefix[j] - prefix[i] = k` rearranges to `prefix[i] = prefix[j] - k`. At each position, ask "how many earlier prefix sums equal `current - k`?"

| Operation | Without Prefix | With Prefix |
|-----------|---------------|-------------|
| Build | — | O(n) |
| Single range query | O(n) | O(1) |
| m range queries | O(m * n) | O(m + n) |

**Common mistakes:**
- Forgetting `{0: 1}` initialization — misses subarrays starting at index 0
- Storing before looking up — can match current position with itself
- Building a full prefix array when a running variable is enough

**Complexity:** O(n) time, O(n) space.

---

### 4. In-Place Modification

*TODO — upcoming*

---

### 5. Kadane's Algorithm (Max Subarray)

*TODO — upcoming*

---

## Problem Bank & Gotchas

### Two Pointers

| Problem | LC # | Gotcha |
|---------|------|--------|
| Reverse String | 344 | Use `i < j` not `i != j` — even-length arrays cause pointers to cross |
| Two Sum II (sorted) | 167 | Don't use a hash map — the sorted property means two pointers is O(1) space |
| Container With Most Water | 11 | Move the **shorter** pointer — only move that can improve area. That's the greedy proof. |
| Valid Palindrome | 125 | Skip non-alphanumeric chars with `isalnum()`. Don't forget `lower()`. |
| 3Sum | 15 | Sort first, fix one number, two-pointer the rest. Skip duplicates at all three levels or you'll get duplicate triplets. |
| Trapping Rain Water | 42 | Hard. Two pointers with `left_max`/`right_max` tracking. Water at position = `min(left_max, right_max) - height[i]`. |

### Frequency Counting

| Problem | LC # | Gotcha |
|---------|------|--------|
| Valid Anagram | 242 | Check `len(s) != len(t)` first — early exit. Single map with build-up/tear-down, not two maps. |
| Find All Duplicates | 442 | Can also solve with O(1) space using index-as-hash (negate trick) — in-place pattern |
| Group Anagrams | 49 | Use `sorted(word)` as key. Don't use `dict.get(k,[]) + [item]` — use `defaultdict(list).append()` to avoid O(n²) |
| Top K Frequent Elements | 347 | Count frequencies, then use heap or bucket sort. Bucket sort gives O(n) — index = frequency, value = list of elements |
| First Unique Character | 387 | Build freq map, then scan string again (not the map) to preserve order |

### Prefix Sums

| Problem | LC # | Gotcha |
|---------|------|--------|
| Range Sum Query | 303 | Prefix array has length `n+1` starting with `0` — avoids edge case at index 0 |
| Subarray Sum Equals K | 560 | Initialize `seen = {0: 1}`. Lookup BEFORE store. No prefix array needed — running variable is enough. |
| Product of Array Except Self | 238 | Two passes: left-to-right prefix products, then right-to-left. Avoids division (which breaks on zeros). |
| Contiguous Array (0s and 1s) | 525 | Treat 0 as -1, then it's subarray-sum-equals-k with k=0. Same prefix + hashmap pattern. |

### In-Place Modification

| Problem | LC # | Gotcha |
|---------|------|--------|
| Move Zeroes | 283 | Read/write pointer. Swap non-zeros to `write` position. Zeroes collect at end naturally. |
| Remove Duplicates (sorted) | 26 | `write` pointer advances only when value changes. Return `write` as new length. |
| Sort Colors | 75 | Dutch National Flag: three pointers (low, mid, high). `mid` scans, swaps 0s left and 2s right. Don't advance `mid` after swapping from high — the swapped value hasn't been checked yet. |
| Find All Duplicates | 442 | Index-as-hash: `abs(num)-1` maps value to index. Negate to mark seen. Already negative = duplicate. |
| First Missing Positive | 41 | Hard. Swap each value to its "home" index (`nums[i]` goes to `nums[nums[i]-1]`). Then scan for first mismatch. Ignore values ≤ 0 or > n. |

### Kadane's Algorithm

| Problem | LC # | Gotcha |
|---------|------|--------|
| Maximum Subarray | 53 | Reset running sum to current element when sum goes negative. Track global max separately. |
| Maximum Product Subarray | 152 | Track both `max_prod` AND `min_prod` — a negative times a negative can become the new max. Swap them when current is negative. |

---

## Tips & Edge Cases

- Always check: empty array/string, single element, all same values, already sorted / reverse sorted
- In interviews, solve the exact problem asked — don't over-generalize
- Python: use `snake_case` not `camelCase`
- When asked "can you do O(1) space?", think about using the input array itself as storage (in-place modification)

## Problems Solved

| Problem | Pattern | Complexity | Path |
|---------|---------|------------|------|
| Reverse String | Two Pointers | O(n) / O(1) | `problems/two-pointers/reverse-string/` |
| Container With Most Water | Two Pointers | O(n) / O(1) | `problems/two-pointers/container-with-most-water/` |
| Find All Duplicates | Frequency Counting | O(n) / O(n) | `problems/frequency-counting/find-all-duplicates/` |
| Group Anagrams | Frequency Counting | O(nk log k) / O(nk) | `problems/frequency-counting/group-anagrams/` |
| Running Sum | Prefix Sums | O(n) / O(1) | `problems/prefix-sums/running-sum/` |
| Subarray Sum Equals K | Prefix Sums + Freq Count | O(n) / O(n) | `problems/subarray-sum-equals-k/` |
