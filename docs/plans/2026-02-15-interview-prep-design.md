# Interview Prep Repository Design

**Date**: 2026-02-15
**Status**: Approved

## Goals

- Systematic topic-based study for software engineering interviews (DSA, system design, coding, behavioral)
- Reference library of patterns, templates, and cheat sheets
- Company-specific preparation for a mix of company sizes (FAANG through startups)
- Multi-language solutions: Python (primary), Java/C++ (secondary)

## Structure

```
InterviewPrep/
├── README.md
├── progress.md
├── .gitignore
├── topics/
│   ├── arrays-and-strings/
│   ├── linked-lists/
│   ├── stacks-and-queues/
│   ├── hash-maps/
│   ├── trees/
│   ├── graphs/
│   ├── heaps-and-priority-queues/
│   ├── dynamic-programming/
│   ├── sorting-and-searching/
│   ├── backtracking/
│   ├── greedy/
│   ├── bit-manipulation/
│   ├── math-and-geometry/
│   ├── intervals/
│   ├── sliding-window/
│   ├── two-pointers/
│   ├── tries/
│   ├── union-find/
│   ├── system-design/
│   ├── object-oriented-design/
│   └── behavioral/
│       ├── notes.md
│       └── stories/
│           ├── leadership.md
│           ├── conflict-resolution.md
│           ├── failure-and-learning.md
│           ├── technical-decision.md
│           └── teamwork.md
├── patterns/
│   ├── sliding-window.md
│   ├── two-pointers.md
│   ├── fast-slow-pointers.md
│   ├── merge-intervals.md
│   ├── cyclic-sort.md
│   ├── bfs.md
│   ├── dfs.md
│   ├── binary-search-variations.md
│   ├── top-k-elements.md
│   ├── topological-sort.md
│   ├── dynamic-programming-patterns.md
│   ├── backtracking-template.md
│   ├── monotonic-stack.md
│   └── trie-operations.md
├── templates/
│   ├── python/
│   │   ├── binary-search.py
│   │   ├── bfs.py
│   │   ├── dfs.py
│   │   ├── sliding-window.py
│   │   ├── union-find.py
│   │   └── trie.py
│   ├── java/
│   │   ├── BinarySearch.java
│   │   ├── BFS.java
│   │   ├── DFS.java
│   │   └── ...
│   └── cheat-sheets/
│       ├── complexity-cheat-sheet.md
│       ├── java-collections.md
│       ├── python-builtins.md
│       └── system-design-checklist.md
├── companies/
│   ├── google/
│   │   ├── notes.md
│   │   └── problems/
│   ├── amazon/
│   │   ├── notes.md
│   │   ├── problems/
│   │   └── behavioral/
│   └── ...
└── docs/
    └── plans/
```

## Per-Topic Structure

Each topic folder follows a consistent layout:

```
<topic>/
├── notes.md              # Key concepts, complexity analysis, when to use
└── problems/
    └── <problem-name>/
        ├── README.md     # Problem statement, approach, complexity, edge cases
        ├── solution.py
        └── solution.java
```

## Reference Library

- **patterns/**: Markdown files explaining when and how to apply each algorithmic pattern, with a small example.
- **templates/**: Copy-paste-ready code skeletons per language (Python, Java).
- **cheat-sheets/**: Quick-reference material for syntax, complexity, and system design frameworks.

## Company-Specific Prep

- Created per-company as targeting begins.
- Each company folder has process notes, commonly reported problems, and optionally company-specific behavioral prep.
- General behavioral STAR stories live in `topics/behavioral/stories/`.

## Progress Tracking

`progress.md` tracks topics studied, problems solved per topic, and confidence level. Updated manually as study progresses.

## Design Decisions

- **Topic-first organization** chosen over problem-centric or phase-based because it aligns with systematic study and easy topic review.
- **Patterns separate from topics** so they serve as a quick-reference library independent of study flow.
- **No build tools or frameworks** — plain files (markdown, .py, .java) to keep things simple and focused on content.
- **Git-tracked** for progress history and to prevent lost work.
