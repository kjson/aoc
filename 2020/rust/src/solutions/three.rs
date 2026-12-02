

fn find_trees(rows: &[&str], right: usize, down: usize) -> u32 {
    let mut num_tress = 0;
    let mut index = 0;
    let mut row_num = 0;
    for &row in rows.iter() {
        if row_num % down == 0 {
            let position = index % row.len();
            let value = row
                .chars()
                .nth(position)
                .expect("Something wrong")
                .to_string();
            // println!("{}, {}, {}, {}", row, index, position, value);
            if value == "#" {
                num_tress += 1;
            }
            index += right;
        }
        row_num += 1;
    }
    return num_tress;
}

pub fn run() {
    let _trees = vec![
        "..##.......",
        "#...#...#..",
        ".#....#..#.",
        "..#.#...#.#",
        ".#...##..#.",
        "..#.##.....",
        ".#.#.#....#",
        ".#........#",
        "#.##...#...",
        "#...##....#",
        ".#..#...#.#",
    ];

    let input = std::fs::read_to_string("../inputs/03.txt").expect("missing input");
    let all_trees: Vec<&str> = input.lines().collect();

    let combos = vec![(1, 1), (3, 1), (5, 1), (7, 1), (1, 2)];

    for (right, down) in combos {
        println!("{}", find_trees(&all_trees, right, down));
    }


}