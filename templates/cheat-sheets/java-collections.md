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
