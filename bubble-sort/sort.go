package main

type Sort struct {}

// BubbleSort is a simple comparison-based sorting algorithm.
// It repeatedly steps through the list, compares adjacent elements,
// and swaps them if they are in the wrong order.
// Time Complexity: O(n²) in worst and average case.  Stable sort.
func (s *Sort) BubbleSort(arr []int) []int {
	for i := 0; i < len(arr)-1; i++ {
		// Last i elements are already in place
		for j := 0; j < len(arr)-i-1; j++ {
			// Compare adjacent pairs
			if arr[j] > arr[j+1] {
				// Swap if the current element is greater than next element
				temp := arr[j]
				arr[j] = arr[j+1]
				arr[j+1] = temp
			}
		}
	}
	return arr
}