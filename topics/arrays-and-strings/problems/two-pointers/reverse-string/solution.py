input = ['h', 'e', 'l', 'l', 'o']

i, j = 0, len(input)-1

while i < j:
    input[i], input[j] = input[j], input[i]
    i += 1
    j -= 1



