


fn find_corrupt(passwords: &[(usize, usize, &str, &str)]) -> u32 {
    let mut corrupt = 0;
    for &(lower, upper, letter, password) in passwords.iter() {
        let count = password.matches(letter).count();
        if !(count < lower || count > upper) {
            // println!("{}, {}, {}, {}", lower, upper, letter, password);
            corrupt += 1;
        }
    }

    return corrupt;
}

fn find_corrupt_2(passwords: &[(usize, usize, &str, &str)]) -> u32 {
    let mut valid = 0;
    for &(lower, upper, letter, password) in passwords.iter() {
        let lower_index_value = password
            .chars()
            .nth(lower - 1)
            .expect("lower index not in string.")
            .to_string();
        let upper_index_value = password
            .chars()
            .nth(upper - 1)
            .expect("upper index not in string.")
            .to_string();
        let only_lower = lower_index_value == letter && upper_index_value != letter;
        let only_upper = lower_index_value != letter && upper_index_value == letter;
        if only_lower || only_upper {
            // println!("{}, {}, {}, {}", lower, upper, letter, password);
            valid += 1;
        }
    }

    return valid;
}

pub fn run() {
    let input = std::fs::read_to_string("../inputs/02.txt").expect("missing input");
    // Each line looks like "1-3 a: abcde".
    let passwords: Vec<(usize, usize, &str, &str)> = input
        .lines()
        .map(|line| {
            let (range, rest) = line.split_once(' ').unwrap();
            let (lower, upper) = range.split_once('-').unwrap();
            let (letter, password) = rest.split_once(": ").unwrap();
            (lower.parse().unwrap(), upper.parse().unwrap(), letter, password)
        })
        .collect();

    let _num_corrupt_test = vec![
        (1, 3, "a", "abcde"),
        (1, 3, "b", "cdefg"),
        (2, 9, "c", "ccccccccc"),
    ];

    let num_corrupt = find_corrupt(&passwords);
    println!("{}", num_corrupt);

    let num_corrupt_2 = find_corrupt_2(&passwords);
    println!("{}", num_corrupt_2);
}