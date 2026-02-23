// Sliding Window templates for fixed-size and variable-size windows.
// Fixed: finds the maximum sum of any subarray of size k.
// Variable: general template for variable-size window problems.
package main

import "fmt"

// slidingWindow is a fixed-size sliding window template.
// Returns the maximum sum of any contiguous subarray of size k.
func slidingWindow(arr []int, k int) int {
	windowSum := 0
	for i := 0; i < k; i++ {
		windowSum += arr[i]
	}
	maxSum := windowSum
	for i := k; i < len(arr); i++ {
		windowSum += arr[i] - arr[i-k]
		if windowSum > maxSum {
			maxSum = windowSum
		}
	}
	return maxSum
}

// variableSlidingWindow is a variable-size sliding window template.
// Adapt the expand/shrink logic and result tracking to your problem.
func variableSlidingWindow(s string) int {
	left := 0
	result := 0
	window := map[byte]int{} // or other state
	_ = window
	for right := 0; right < len(s); right++ {
		// expand window: add s[right]
		for left <= right { // window invalid condition
			// shrink window: remove s[left]
			left++
		}
		if right-left+1 > result {
			result = right - left + 1
		}
	}
	return result
}

func main() {
	arr := []int{1, 4, 2, 10, 2, 3, 1, 0, 20}
	fmt.Println(slidingWindow(arr, 4)) // 24

	fmt.Println(variableSlidingWindow("abcabc")) // template placeholder
}
