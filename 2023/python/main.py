import os
import requests

from solutions.one import one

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

    
    def fetch_input(self):
        response = requests.get(self.url, cookies=self.cookies)
        if response.status_code == 200:
            return response.text
        elif response.status_code == 404:
            raise ValueError(f"Puzzle for year {year} and day {day} not available yet.")
        else:
            raise RuntimeError(f"Failed to fetch input: {response.status_code}, {response.text}")

    def parsed_input(self):
        return self.fetch_input().split('\n')



def main():
    inputs = ProblemInput(2023, 1).parsed_input()
    print(one(inputs))


if __name__ == "__main__":
    main()