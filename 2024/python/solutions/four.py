def count_word_occurrences(grid, word):
    rows, cols = len(grid), len(grid[0])
    word_length = len(word)
    directions = [
        (0, 1),   # Right
        (1, 0),   # Down
        (1, 1),   # Diagonal down-right
        (1, -1),  # Diagonal down-left
        (0, -1),  # Left
        (-1, 0),  # Up
        (-1, -1), # Diagonal up-left
        (-1, 1)   # Diagonal up-right
    ]
    count = 0

    def is_valid_position(r, c):
        return 0 <= r < rows and 0 <= c < cols

    def find_word_from(r, c, dr, dc):
        for i in range(word_length):
            nr, nc = r + i * dr, c + i * dc
            if not is_valid_position(nr, nc) or grid[nr][nc] != word[i]:
                return False
        return True

    for r in range(rows):
        for c in range(cols):
            for dr, dc in directions:
                if find_word_from(r, c, dr, dc):
                    count += 1

    return count




def part_one(inputs: list) -> int:
    return count_word_occurrences(inputs, 'XMAS')


def part_two(inputs: list) -> int:
    return


def solve(inputs):
    return part_one(inputs), part_two(inputs)