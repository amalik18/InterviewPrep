# Interview Prep Repository

## Purpose

Personal knowledge base for systematic software engineering interview preparation. This is a **study reference repo** — it contains notes, patterns, templates, and problem solutions, not a runnable application.

## Languages

- **Primary:** Python
- **Secondary:** Java, Golang

## Repo Structure

```
topics/          — 21 DSA + design + behavioral topic folders, each with notes.md + problems/
patterns/        — 14 algorithmic pattern guides (sliding window, two pointers, BFS/DFS, DP, etc.)
templates/       — Reusable code skeletons in Python, Java, and Go, plus cheat sheets
companies/       — Company-specific prep (Amazon, Google, Meta) with notes + problems
docs/plans/      — Design docs for this repo's structure
progress.md      — Study tracker (topic, problems solved, confidence 1-5, last studied)
```

### Topic Folders (`topics/<topic-name>/`)

Each topic folder contains:
- `notes.md` — Key concepts, common patterns, complexity reference, tips, resources
- `problems/` — Solved problems, each in its own subfolder with solution + README

### Pattern Guides (`patterns/`)

Each file covers: when to use, how it works, template code (Python + Java + Go), example problem, complexity.

### Templates (`templates/`)

- `python/`, `java/`, and `go/` — Copy-paste algorithm skeletons (binary search, BFS, DFS, sliding window, trie, union-find)
- `cheat-sheets/` — Quick-reference for complexity, Python builtins, Java collections, system design

### Company Folders (`companies/<company>/`)

Each has `notes.md` (interview process, what they look for, tips) and `problems/` for tagged problems.

## Conventions

- **Problem solutions** go in `topics/<topic>/problems/<pattern>/<problem-name>/solution.py` (or `.java`/`.go`)
- Problems are organized by **pattern within each topic** (e.g., `arrays-and-strings/problems/two-pointers/reverse-string/`)
- **Progress tracking** — update `progress.md` after studying a topic or solving problems
- Notes and patterns use **markdown** with consistent heading structure
- Templates provide **Python, Java, and Go** implementations where applicable
- Behavioral stories follow **STAR format** (Situation, Task, Action, Result) in `topics/behavioral/stories/`

## Company Guides

- `companies/databricks/databricks-swe-guide.md` — Comprehensive SWE interview guide (~4000 lines, merged from 5 sources + staff-deep-dive)
- `companies/databricks/databricks-sa-guide.md` — SA interview guide (~940 lines, merged from 2 sources)
- `companies/fundamental/fundamental-guide.md` — Interview guide (~2100 lines, includes staff-deep-dive content)
- Root-level `staff-deep-dive.md` — Original reference dump; content has been woven into the company guides above

## Interactive Study System

The repo supports an interactive study flow for each topic:

```
Step 1: LEARN    → Concepts, key patterns, complexity, when to use
Step 2: EXAMPLE  → Walked-through solved problem
Step 3: PRACTICE → Code a simple problem (solution goes in problems/<pattern>/<problem>/)
Step 4: INTERVIEW → Databricks-level problem simulating a real interview
```

Topics are covered simple → complex, and within each topic, every pattern is covered before moving on.

### Current Study Progress

**Target:** Databricks SWE interview

| Topic | Patterns | Status |
|-------|----------|--------|
| Arrays & Strings | Two Pointers | Done (reverse string, container with most water) |
| Arrays & Strings | Frequency Counting | Done (find all duplicates, group anagrams) |
| Arrays & Strings | Prefix Sums | Done (running sum, subarray sum equals k) |
| Arrays & Strings | In-Place Modification | In progress (sort colors next) |
| Arrays & Strings | Kadane's Algorithm | Not started |
| Hash Maps | — | Not started |
| Sliding Window | — | Not started |
| Binary Search | — | Not started |
| Trees | — | Not started |
| Graphs | — | Not started |
| Heaps | — | Not started |
| Dynamic Programming | — | Not started |
| Concurrency | — | Not started |
| System Design | — | Not started |

## How to Help

When assisting with this repo:
- **Interactive study:** Follow the Learn → Example → Practice → Interview flow. Check solutions when asked, give feedback on correctness, complexity, and style. Update `notes.md` after completing each pattern.
- **Adding a problem solution:** Create `topics/<topic>/problems/<pattern>/<problem-name>/solution.py` and a `README.md` with approach, time/space complexity, and key insights
- **Filling in notes:** Populate the placeholder sections in `notes.md` files with concise, interview-focused content. Include code samples, complexity tables, and gotchas.
- **Filling in patterns:** Complete the template sections in `patterns/*.md` with working code and clear explanations
- **Company prep:** Add interview process details, common question types, and tips to company `notes.md` files
- **New topics/companies:** Follow existing folder structure and template format
- When writing solutions, include **time and space complexity** analysis
- Keep explanations concise and interview-oriented — focus on what you'd say in an interview
