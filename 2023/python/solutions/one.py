def part_one(inputs: list) -> int:
    # Initialize a variable to store the sum of calibration values
    total_sum = 0

    # Iterate over each line in the calibration document
    for line in inputs:
        first_digit = next((char for char in line if char.isdigit()), None)
        last_digit = next((char for char in reversed(line) if char.isdigit()), None)
        if first_digit and last_digit:
            calibration_value = int(first_digit + last_digit)
            total_sum += calibration_value

    return total_sum

spelled_out_digits = {
    "one": "1",
    "two": "2",
    "three": "3",
    "four": "4",
    "five": "5",
    "six": "6",
    "seven": "7",
    "eight": "8",
    "nine": "9"
}

def replace_spelled_out_digits(line):
    for word, digit in spelled_out_digits.items():
        line = line.replace(word, digit)
    return line

def part_two(inputs: list) -> int:
    # Initialize a variable to store the sum of calibration values
    total_sum = 0

    # Iterate over each line in the calibration document
    for line in inputs:
        # Replace spelled-out digits with their numeric values
        line = replace_spelled_out_digits(line)
        
        # Find the first digit in the line
        first_digit = next((char for char in line if char.isdigit()), None)
        # Find the last digit in the line
        last_digit = next((char for char in reversed(line) if char.isdigit()), None)
        
        # Combine the digits into a two-digit number and add it to the total sum
        if first_digit and last_digit:
            calibration_value = int(first_digit + last_digit)
            total_sum += calibration_value
    
    return total_sum

def one(inputs) -> int:
    return part_one(inputs), part_two(inputs)
    
