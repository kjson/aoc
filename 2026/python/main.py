import importlib
import sys

if len(sys.argv) < 2:
    sys.exit("usage: python3 main.py <day>")

day = int(sys.argv[1])
solution = importlib.import_module(f"day{day:02d}")
with open(f"../inputs/{day:02d}.txt") as f:
    data = f.read()

print("part 1:", solution.part1(data))
print("part 2:", solution.part2(data))
