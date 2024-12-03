
def get_lists(inputs: list) -> tuple:
    left = []
    right = []

    parsed = (i.split('   ') for i in inputs if i)

    for l, r in parsed:
        left.append(int(l))
        right.append(int(r))

    return left, right

def part_one(inputs: list) -> int:
    left, right = get_lists(inputs)

    left.sort()
    right.sort()

    total_diff = 0
    for l, r in zip(left, right):
        total_diff += r - l if r > l else l - r

    return total_diff

def part_two(inputs: list) -> int:
    left, right = get_lists(inputs)

    count = {}
    for r in right:
        count[r] = count.get(r, 0) + 1

    total = 0
    for l in left:
        if count.get(l):
            total += l * count[l]

    return total

def solve(inputs):
    return part_one(inputs), part_two(inputs)
