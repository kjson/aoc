
def parse_input(inputs: str) -> list:
    return (list(map(int, input.split(' '))) for input in inputs if input)


def check_report(report: list, damper: bool = False) -> bool:
    descending = all(l > r and 0 < abs(l - r) <= 3 for l, r in zip(report, report[1:]))
    ascending = all(l < r and 0 < abs(l - r) <= 3 for l, r in zip(report, report[1:]))
    dampener = damper and any(check_report(report[:i] + report[i + 1:]) for i in range(len(report)))
    return descending or ascending or dampener


def part_one(inputs: list) -> int:
    return sum(1 for report in parse_input(inputs) if check_report(report))


def part_two(inputs: list) -> int:
    return sum(1 for report in parse_input(inputs) if check_report(report, damper=True))


def solve(inputs):
    return part_one(inputs), part_two(inputs)
