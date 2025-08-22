package main

import (
	"fmt"
)

func main() {
	// Create Sort instance
	s := Sort{}

	// Test arrays
	arr1 := []int{64, 34, 25, 12, 22, 11, 90}

	fmt.Println("Original Array 1:", arr1)

	// Bubble Sort
	bubbleSorted := s.BubbleSort(append([]int{}, arr1...)) // copy to avoid modifying original
	fmt.Println("\nBubble Sort Result:", bubbleSorted)
}