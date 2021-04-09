use std::fmt;

struct Summands {
    x: i32,
    y: i32,
    z: i32,
}


#[derive(Debug, Clone)]
struct NoSummandsError;

impl fmt::Display for NoSummandsError {
    fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
        write!(f, "Could not find summands that sum to target number")
    }
}

// Finds the first summand equal to sum.
fn summands(numbers: &[i32], sum: i32) -> Result<Summands, NoSummandsError> {
    for &x in numbers.iter() {
        for &y in numbers.iter() {
            for &z in numbers.iter() {
                if x + y + z == sum {
                    return Ok(Summands { x, y, z });
                }
            }
        }
    }

    Err(NoSummandsError)
}

pub fn run() {
    let input = std::fs::read_to_string("../inputs/01.txt").expect("missing input");
    let report: Vec<i32> = input.lines().map(|line| line.parse().unwrap()).collect();

    let summands = summands(&report, 2020).expect("Couldn't find any summands that sum to 2020");
    println!("{}", summands.x * summands.y * summands.z);
}