import os
import requests

from solutions import one, two, three, four

class ProblemInput:
    def __init__(self, year, day):
        self.year = year
        self.day = day

    @property
    def url(self):
        return f'https://adventofcode.com/{self.year}/day/{self.day}/input'

    @property
    def cookies(self):
        session_cookie = os.getenv("AOC_SESSION")
        if not session_cookie:
            raise EnvironmentError("The AOC_SESSION environment variable is not set.")
        return {"session": session_cookie}

    @property
    def data(self):
        return self.parsed_input()

    def fetch_input(self):
        response = requests.get(self.url, cookies=self.cookies)
        if response.status_code == 200:
            return response.text
        elif response.status_code == 404:
            raise ValueError(f"Puzzle for year {self.year} and day {self.day} not available yet.")
        else:
            raise RuntimeError(f"Failed to fetch input: {response.status_code}, {response.text}")

    def parsed_input(self):
        return self.fetch_input().split('\n')


def main():
    solutions = [
        # one.solve(ProblemInput(2024, 1).data),
        # two.solve(ProblemInput(2024, 2).data),
        # three.solve(ProblemInput(2024, 3).data),
        four.solve(ProblemInput(2024, 4).data),
    ]

    for i, (part_one, part_two) in enumerate(solutions, start=1):
        print(f"Day {i} -- Part One: {part_one}, Part Two: {part_two}")


if __name__ == "__main__":
    main()