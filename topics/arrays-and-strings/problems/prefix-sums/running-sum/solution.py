
class RangeSumQuery:
    def __init__(self, input_arr):
        self.to_ret = [0] * (len(input_arr) + 1)
        for i in range(len(input_arr)):
            self.to_ret[i + 1] = self.to_ret[i] + input_arr[i]



def main():
    range_sum = RangeSumQuery([1, 2, 3, 4])
    range_sum2 = RangeSumQuery([3, 1, 2, 10, 1])

    print(range_sum.to_ret[1:])
    print(range_sum2.to_ret[1:])
