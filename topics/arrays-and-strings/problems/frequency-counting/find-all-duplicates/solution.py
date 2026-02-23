def find_dupes(input_arr, target):
    counter = {}
    for c in input_arr:
        counter[c] = counter.get(c, 0) + 1

    toRet = [key for key, val in counter.items() if val == target]
    return toRet

def main():
    print(find_dupes([4, 3, 2, 7, 8, 2, 3, 1], 2))
