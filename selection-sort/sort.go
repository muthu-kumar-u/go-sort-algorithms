package main

type Sort struct {}

// SelectionSort divides the array into sorted and unsorted parts.
// It repeatedly selects the smallest element from the unsorted subarray
// and puts it at its correct sorted position.
// Time Complexity: O(n²) always.  Not stable.
func (s *Sort) SelectionSort(arr []int) []int {
	for i := 0; i < len(arr); i++ {
		// Assume the element at i is the smallest in remaining list
		for j := i + 1; j < len(arr); j++ {
			// Find a smaller element and swap
			if arr[i] > arr[j] {
				temp := arr[i]
				arr[i] = arr[j]
				arr[j] = temp
			}
		}
	}
	return arr
}
