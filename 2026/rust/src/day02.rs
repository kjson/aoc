const PATTERN: &[u8] = b"roygbv";
const GREEDY_ORDER: &[u8] = b"rvbgyo";

fn position(order: &[u8], color: u8) -> i64 {
    order.iter().position(|&c| c == color).unwrap() as i64
}

fn distance(start: u8, destination: u8) -> i64 {
    (position(PATTERN, destination) - position(PATTERN, start) - 1).rem_euclid(6) + 1
}

fn travel(program: &[u8]) -> i64 {
    let mut current = b'r';
    let mut total = 0;
    for &next in program {
        total += distance(current, next);
        current = next;
    }
    total
}

pub fn part1(input: &str) -> i64 {
    travel(input.trim().as_bytes())
}

pub fn part2(input: &str) -> i64 {
    let mut program = input.trim().as_bytes().to_vec();
    program.sort_unstable_by_key(|&c| position(GREEDY_ORDER, c));
    travel(&program)
}
