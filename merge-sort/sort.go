package main

type Sort struct {}

// MergeSort is a divide-and-conquer sorting algorithm.
// It recursively splits the array into halves, sorts them,
// and merges the sorted halves back together.
// Time Complexity: O(n log n) in all cases.  Stable sort.
func (s *Sort) MergeSort(arr []int) []int {
	if len(arr) <= 1 {
		return arr
	}

	mid := len(arr) / 2
	leftHalf := make([]int, mid)
	copy(leftHalf, arr[:mid])

	rightHalf := make([]int, len(arr)-mid)
	copy(rightHalf, arr[mid:])

	s.MergeSort(leftHalf)
	s.MergeSort(rightHalf)
	s.merge(leftHalf, rightHalf, arr)

	return arr
}

// merge is a helper for MergeSort.
// It combines two sorted halves into a single sorted array.
// Time Complexity: O(n), where n = len(lH) + len(rH).
func (s *Sort) merge(lH, rH, arr []int) {
	i, j, k := 0, 0, 0

	for i < len(lH) && j < len(rH) {
		if lH[i] < rH[j] {
			arr[k] = lH[i]
			i++
		} else {
			arr[k] = rH[j]
			j++
		}
		k++
	}

	for i < len(lH) {
		arr[k] = lH[i]
		i++
		k++
	}

	for j < len(rH) {
		arr[k] = rH[j]
		j++
		k++
	}
}
