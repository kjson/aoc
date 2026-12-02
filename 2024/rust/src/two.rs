fn check_report(report: &[i32], damper: bool) -> bool {
    // Helper function to check if the sequence is strictly descending or ascending
    let is_descending = report.windows(2).all(|pair| pair[0] > pair[1] && (pair[0] - pair[1]).abs() <= 3);
    let is_ascending = report.windows(2).all(|pair| pair[0] < pair[1] && (pair[1] - pair[0]).abs() <= 3);

    if is_descending || is_ascending {
        return true;
    }

    if damper {
        // Try removing each element and rechecking
        for i in 0..report.len() {
            let mut new_report = report.to_vec();
            new_report.remove(i);
            if check_report(&new_report, false) {
                return true;
            }
        }
    }

    false
}
