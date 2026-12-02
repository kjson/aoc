use std::cmp::Reverse;
use std::collections::HashMap;

fn ranked(input: &str) -> Vec<(i64, usize)> {
    let mut counts: HashMap<i64, usize> = HashMap::new();
    for n in input.lines().map(|line| line.parse().unwrap()) {
        *counts.entry(n).or_default() += 1;
    }
    let mut ranked: Vec<_> = counts.into_iter().collect();
    ranked.sort_unstable_by_key(|&(n, count)| (Reverse(count), n));
    ranked
}

pub fn part1(input: &str) -> i64 {
    ranked(input).iter().take(3).map(|&(n, _)| n).product()
}

pub fn part2(input: &str) -> i64 {
    ranked(input)
        .iter()
        .rev()
        .take(3)
        .map(|&(n, _)| n)
        .product()
}
