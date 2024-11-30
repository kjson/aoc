use std::collections::HashMap;
use std::fs::File;
use std::io::{self, BufRead};
use std::path::Path;

#[derive(Debug, Default)]
struct Passport {
    ecl: String,
    pid: String,
    eyr: u16,
    hcl: String,
    byr: u16,
    iyr: u16,
    cid: Option<String>,
    hgt: String,
}

impl Passport {
    // Creates a Passport from a string that looks like:
    fn from_string(passport: &str, validate: bool) -> Result<Passport, &'static str> {
        // Split on the spaces between each pair.
        let pairs = passport.split_whitespace();
        let mut map: HashMap<&str, &str> = HashMap::new();

        for pair in pairs {
            let (key, value) = pair
                .split_once(":")
                .ok_or_else(|| "Could not split pair, missing :")?;
            if map.insert(key, value).is_some() {
                //TODO do I have to do this? Convert String to `static &str.
                return Err(Box::leak(
                    format!("Key {} already exists with value: {}", key, value).into_boxed_str(),
                ));
            }
        }

        let eyr_text = map.get("eyr").ok_or_else(|| "Missing key eyr")?;
        let eyr = eyr_text
            .parse::<u16>()
            .or_else(|_text| Err("Couldn't convert eyr text to u16"))?;

        let byr_text = map.get("byr").ok_or_else(|| "Missing key byr")?;
        let byr = byr_text
            .parse::<u16>()
            .or_else(|_text| Err("Couldn't convert byr text to u16"))?;

        let iyr_text = map.get("iyr").ok_or_else(|| "Missing key iry")?;
        let iyr = iyr_text
            .parse::<u16>()
            .or_else(|_text| Err("Couldn't convert iyr text to u16"))?;

        let pid = map.get("pid").ok_or_else(|| "Missing key pid")?;
        let ecl = map.get("ecl").ok_or_else(|| "Missing key ecl")?;
        let cid = map.get("cid");
        let hcl = map.get("hgt").ok_or_else(|| "Missing key hgt")?;
        let hgt = map.get("hgt").ok_or_else(|| "Missing key hgt")?;

        // TODO looks kind of weird.
        let passport = Passport {
            ecl: ecl.to_string(),
            pid: pid.to_string(),
            eyr: eyr,
            hgt: hgt.to_string(),
            byr: byr,
            iyr: iyr,
            cid: cid.map(|id| id.to_string()),
            hcl: hcl.to_string(),
        };

        // Check the constraints contraints from part two.
        if validate {
            passport.validate()?;
        }

        Ok(passport)
    }

    fn validate(&self) -> Result<(), &'static str> {
        // Issue date must be in the last 10 years.
        if self.iyr > 2020 || self.iyr < 2010 {
            return Err("iyr must be at least 2010 and at most 2020.");
        }

        // Make sure ecl is one of the valid colors.
        // TODO add this check.
        // if !["amb", "blu", "brn", "gry", "grn", "hzl", "oth"].contains(&self.ecl) {
        //     return Err("ecl must be exactly one of: amb blu brn gry grn hzl oth.");
        // }

        // Check that the height is in correct age.
        if self.hgt.ends_with("cm") {
            match self.hgt.strip_suffix("cm") {
                Some(height) => {
                    let hgt = height.parse::<u8>()?;
                    if hgt < 150 || hgt > 193 {
                        return Err("hgt must be at least 150cm and at most 193cm");
                    }
                }
                None => return Err("could not strip cm."),
            }
        } else {
            match self.hgt.strip_suffix("in") {
                Some(height) => {
                    let hgt = height.parse::<u32>()?;
                    if hgt < 59 || hgt > 76 {
                        return Err("hgt must be at least 59in and at most 76in");
                    }
                }
                None => return Err("Could not strip in,"),
            }
        }

        Ok(())
    }
}

fn parse_lines<P: AsRef<Path>>(filename: P) -> io::Result<Vec<String>> {
    let file = File::open(filename)?;
    let mut lines = vec![];
    for line in io::BufReader::new(file).lines() {
        let succesful_read = line?;
        lines.push(succesful_read);
    }
    Ok(lines)
}

fn combines_lines(lines: Vec<String>, delimiter: &str) -> Vec<String> {
    // Build up a vector of passport strings.
    let mut passport_strings = vec![];
    let mut current_strings = vec![];

    for line in lines {
        // If we hit a blank line, we join the last several lines together
        // and push them into our new list of lines.
        if line.is_empty() {
            passport_strings.push(current_strings.join(delimiter));
            current_strings.clear();
        } else {
            current_strings.push(line);
        }
    }

    // Don't forget the last string.
    if !current_strings.is_empty() {
        passport_strings.push(current_strings.join(delimiter));
    }

    passport_strings
}

fn count_valid(passport_strings: Vec<String>) -> usize {
    let mut num_valid = 0;
    for passport_string in passport_strings {
        let result = Passport::from_string(&passport_string, true);
        match result {
            Ok(password) => {
                num_valid += 1;
            }
            Err(err) => println!("{} - {}", passport_string, err),
        }
    }

    num_valid

    // passport_strings
    //     .iter()
    //     .map(|passport_string| Passport::from_string(passport_string))
    //     .filter(|result| result.is_ok())
    //     .count()
}

pub fn run() {
    let lines = parse_lines("passports.txt").expect("problem reading file.");
    let combined_lines = combines_lines(lines, " ");
    let num_valid = count_valid(combined_lines);
    println!("{}", num_valid);
}
