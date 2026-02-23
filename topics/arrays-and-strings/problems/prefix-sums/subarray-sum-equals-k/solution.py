def subarray_sum_k(input_arr, k):
    seen = {0: 1}
    count = 0
    prefix = 0
    for num in input_arr:
        prefix += num
        count += seen.get(prefix - k, 0)
        seen[prefix] = seen.get(prefix, 0) + 1
    return count

def main():
    subarray_sum_k([1, 1, 1], 2)