package main

import "math/rand/v2"

type Sort struct {}

// QuickSort is a divide-and-conquer sorting algorithm.
// It selects a pivot, partitions the array into two halves,
// and recursively sorts each half.
// Average Time Complexity: O(n log n).  Worst Case: O(n²).  Not stable.
func (s *Sort) QuickSort(arr []int) []int {
	if len(arr) <= 1 {
		return arr
	}

	// Choose a random pivot and move it to the end
	randomPivot := rand.IntN(len(arr))
	arr[randomPivot], arr[len(arr)-1] = arr[len(arr)-1], arr[randomPivot]

	// Partition array around pivot
	pivotIndex := s.partition(arr)

	// Recursively sort elements before and after pivot
	s.QuickSort(arr[:pivotIndex])
	s.QuickSort(arr[pivotIndex+1:])

	return arr
}

// partition is a helper for QuickSort.
// It places the pivot in its correct sorted position
// and rearranges elements smaller to the left, larger to the right.
// Time Complexity: O(n).
func (s *Sort) partition(arr []int) int {
	pivotValue := arr[len(arr)-1]
	i, storeIndex := 0, 0

	for i < len(arr)-1 {
		if arr[i] < pivotValue {
			arr[i], arr[storeIndex] = arr[storeIndex], arr[i]
			storeIndex++
		}
		i++
	}

	// Place pivot in its correct position
	arr[storeIndex], arr[len(arr)-1] = arr[len(arr)-1], arr[storeIndex]
	return storeIndex
}

