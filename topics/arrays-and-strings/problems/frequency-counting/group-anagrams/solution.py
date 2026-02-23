# def get_freq(word):
#     freq = {}
#     for c in word:
#         freq[c] = freq.get(c, 0) + 1
#     return freq
from collections import defaultdict


def group_anagram(input_arr):
    groupings = defaultdict(list)
    for word in input_arr:
        key = ''.join(sorted(word))
        groupings[key].append(word)
    return list(groupings.values())

def main():
    print(group_anagram(["eat", "tea", "tan", "ate", "nat", "bat"]))

