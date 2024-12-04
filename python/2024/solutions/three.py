import re

def part_one(inputs: list) -> int:
    return sum(int(x) * int(y) for section in inputs for x, y in re.findall(r'mul\((\d+),(\d+)\)', section))


def part_two(inputs: list) -> int:
    pattern = r"mul\((\d+),(\d+)\)|(?P<do>do\(\))|(?P<dont>don't\(\))"

    total = 0
    enabled = True

    matches = [match for section in inputs for match in re.findall(pattern, section)]
    for x, y, do, do_not in matches:
        total += int(x) * int(y) if x and y and enabled else 0
        enabled |= do != ""
        enabled &= not do_not != ""

    return total


def solve(inputs):
    return part_one(inputs), part_two(inputs)