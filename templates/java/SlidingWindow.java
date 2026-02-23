// Sliding Window — fixed-size and variable-size templates.
// Fixed-size: O(n) time, O(1) space.
// Variable-size: O(n) time, O(k) space where k = unique elements in window.

import java.util.*;

public class SlidingWindow {

    /** Fixed-size window: returns max sum of any subarray of length k. */
    public static int fixedWindow(int[] arr, int k) {
        int windowSum = 0;
        for (int i = 0; i < k; i++) {
            windowSum += arr[i];
        }
        int maxSum = windowSum;
        for (int i = k; i < arr.length; i++) {
            windowSum += arr[i] - arr[i - k];
            maxSum = Math.max(maxSum, windowSum);
        }
        return maxSum;
    }

    /** Variable-size window: returns length of longest substring without repeating chars. */
    public static int variableWindow(String s) {
        int left = 0;
        int result = 0;
        Map<Character, Integer> window = new HashMap<>(); // char -> count
        for (int right = 0; right < s.length(); right++) {
            char c = s.charAt(right);
            window.put(c, window.getOrDefault(c, 0) + 1);
            while (window.get(c) > 1) { // window invalid condition
                char leftChar = s.charAt(left);
                window.put(leftChar, window.get(leftChar) - 1);
                left++;
            }
            result = Math.max(result, right - left + 1);
        }
        return result;
    }

    public static void main(String[] args) {
        int[] arr = {1, 3, -1, 5, 3, 6, 7};
        System.out.println("Fixed window (k=3): " + fixedWindow(arr, 3)); // 16

        String s = "abcabcbb";
        System.out.println("Variable window: " + variableWindow(s)); // 3
    }
}
