#![feature(str_split_once)]
extern crate clap;

use clap::{App, Arg};

mod solutions;

fn main() {
    let matches = App::new("AOC 2020 solver")
        .version("1.0")
        .author("kjson")
        .about("Solves indivdual AOC 2020 problems ")
        .arg(
            Arg::with_name("problem")
                .required(true)
                .help("Specify a day! E.g. 4 ")
                .index(1),
        )
        .get_matches();

    let problem = matches.value_of("problem").unwrap();

    match problem {
        "1" => solutions::one::run(),
        "2" => solutions::two::run(),
        "3" => solutions::three::run(),
        "4" => solutions::four::run(),
        _ => println!("Day not solved yet.")
    }
}
