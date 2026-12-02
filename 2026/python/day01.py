import collections
import math


def part1(input):
    return math.prod(n for n, _ in collections.Counter(map(int, input.split())).most_common(3))


def part2(input):
    return math.prod(n for n, _ in collections.Counter(map(int, input.split())).most_common()[-3:])
