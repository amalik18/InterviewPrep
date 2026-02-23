// Binary Search on a sorted slice.
// Returns the index of target if found, or -1 if not present.
// Time: O(log n), Space: O(1)
package main

import "fmt"

func binarySearch(arr []int, target int) int {
	lo, hi := 0, len(arr)-1
	for lo <= hi {
		mid := (lo + hi) / 2
		if arr[mid] == target {
			return mid
		} else if arr[mid] < target {
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return -1
}

func main() {
	arr := []int{1, 3, 5, 7, 9, 11}
	fmt.Println(binarySearch(arr, 7))  // 3
	fmt.Println(binarySearch(arr, 4))  // -1
}
