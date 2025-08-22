package main

type Sort struct {}

// InsertionSort builds the final sorted array one item at a time.
// It takes each element and inserts it into its correct position
// in the already sorted part of the array.
// Time Complexity: O(n²) worst, but O(n) best when nearly sorted. Stable.
func (s *Sort) InsertionSort(arr []int) []int {
	for i := 1; i < len(arr); i++ {
		key := arr[i]   // Element to be inserted
		j := i - 1

		// Shift elements in sorted part that are greater than key
		for j >= 0 && arr[j] > key {
			arr[j+1] = arr[j] // Move element one position to the right
			j--
		}

		// Insert key in correct position
		arr[j+1] = key
	}
	return arr
}