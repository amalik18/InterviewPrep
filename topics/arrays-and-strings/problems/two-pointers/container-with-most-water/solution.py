def get_max_water_level(input_arr):
    i, j = 0, len(input_arr) - 1
    max_area = 0
    # since we're converging: i < j
    while i < j:
        height = min(input_arr[i], input_arr[j])
        width = j - i
        area = height * width
        max_area = max(max_area, area)

        if input_arr[i] < input_arr[j]:
            i += 1
        else:
            j -= 1
    return max_area

def main():
    print(get_max_water_level([1, 8, 6, 2, 5, 4, 8, 3, 7]))