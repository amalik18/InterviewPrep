def sliding_window(arr, k):
    """Fixed-size sliding window template."""
    window_sum = sum(arr[:k])
    max_sum = window_sum
    for i in range(k, len(arr)):
        window_sum += arr[i] - arr[i - k]
        max_sum = max(max_sum, window_sum)
    return max_sum


def variable_sliding_window(s):
    """Variable-size sliding window template."""
    left = 0
    result = 0
    window = {}  # or other state
    for right in range(len(s)):
        # expand window: add s[right]
        while left <= right:  # window invalid condition
            # shrink window: remove s[left]
            left += 1
        result = max(result, right - left + 1)
    return result
