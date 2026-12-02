mod day01;
mod day02;
mod day03;
mod day04;
mod day05;
mod day06;
mod day07;
mod day08;
mod day09;
mod day10;
mod day11;
mod day12;

macro_rules! run {
    ($day:expr, $($n:literal => $m:ident),* $(,)?) => {
        match $day {
            $($n => {
                let input = std::fs::read_to_string(format!("../inputs/{:02}.txt", $n))
                    .expect("missing input");
                println!("part 1: {}", $m::part1(&input));
                println!("part 2: {}", $m::part2(&input));
            })*
            _ => eprintln!("no such day"),
        }
    };
}

fn main() {
    let day: u32 = std::env::args()
        .nth(1)
        .and_then(|a| a.parse().ok())
        .expect("usage: cargo run -- <day>");
    run!(day,
        1 => day01,
        2 => day02,
        3 => day03,
        4 => day04,
        5 => day05,
        6 => day06,
        7 => day07,
        8 => day08,
        9 => day09,
        10 => day10,
        11 => day11,
        12 => day12,
    );
}
