# Go - Sorting Algorithms

A collection of classic sorting algorithm implementations in Go (Golang).
This repository is part of my journey to learn and practice algorithms daily, covering fundamental sorting techniques.

---

## Implemented Algorithms

- Bubble Sort – Repeatedly swaps adjacent elements until sorted (O(n²)).

- Selection Sort – Repeatedly selects the minimum element and places it in order (O(n²)).

- Insertion Sort – Builds the sorted array one item at a time, efficient for nearly sorted input (O(n²), O(n) best).

- Merge Sort – Divide & conquer algorithm that splits, sorts, and merges arrays (O(n log n)).

- Quick Sort – Efficient divide & conquer algorithm using partitioning (O(n log n) average, O(n²) worst).

## Purpose

- Practice and compare different sorting techniques.

- Understand their time & space complexities.

- Provide a clean and modular Go implementation for learners.

## Time & Space Complexity

| Algorithm      | Best Case  | Average Case | Worst Case | Space Complexity | Stable |
| -------------- | ---------- | ------------ | ---------- | ---------------- | ------ |
| Bubble Sort    | O(n)       | O(n²)        | O(n²)      | O(1)             | ✅     |
| Selection Sort | O(n²)      | O(n²)        | O(n²)      | O(1)             | ❌     |
| Insertion Sort | O(n)       | O(n²)        | O(n²)      | O(1)             | ✅     |
| Merge Sort     | O(n log n) | O(n log n)   | O(n log n) | O(n)             | ✅     |
| Quick Sort     | O(n log n) | O(n log n)   | O(n²)      | O(log n)         | ❌     |
