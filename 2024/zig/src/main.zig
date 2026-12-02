const std = @import("std");

fn digitFromWord(word: []const u8) ?u8 {
    if (std.mem.eql(u8, word, "one")) {
        return 1;
    } else if (std.mem.eql(u8, word, "two")) {
        return 2;
    } else if (std.mem.eql(u8, word, "three")) {
        return 3;
    } else if (std.mem.eql(u8, word, "four")) {
        return 4;
    } else if (std.mem.eql(u8, word, "five")) {
        return 5;
    } else if (std.mem.eql(u8, word, "six")) {
        return 6;
    } else if (std.mem.eql(u8, word, "seven")) {
        return 7;
    } else if (std.mem.eql(u8, word, "eight")) {
        return 8;
    } else if (std.mem.eql(u8, word, "nine")) {
        return 9;
    }
    return null;
}

fn parseDigit(input: []const u8, start: usize, end: usize) ?u8 {
    var index: usize = start;
    while (index < end) : (index += 1) {
        const c = input[index];
        if (std.ascii.isDigit(c)) {
            return c - '0';
        } else if (std.ascii.isLower(c)) {
            // Find the end of the word
            const wordEnd = std.mem.indexOf(input[index..end], &std.ascii.isNotLower) orelse end;
            const word = input[index..wordEnd];
            const digit = digitFromWord(word);
            if (digit) return digit;

            // Skip past the processed word
            index = wordEnd - 1;
        }
    }
    return null;
}

fn calibrationValue(line: []const u8) u8 {
    const firstDigit = parseDigit(line, 0, line.len) orelse 0;
    const lastDigit = parseDigit(line, 0, line.len).?; // Last valid digit
    return firstDigit * 10 + lastDigit;
}

fn one(input: []const u8) i32 {
    var sum: i32 = 0;
    var lines = std.mem.split(input, "\n");
    while (lines.next()) |line| {
        if (line.len > 0) {
            sum += calibrationValue(line);
        }
    }
    return sum;
}

fn fetchAdventOfCodeInput(allocator: *std.mem.Allocator, year: i32, day: i32) ![]u8 {
    const url = try std.fmt.allocPrint(allocator, "https://adventofcode.com/{}/day/{}/input", .{ year, day });
    defer allocator.free(url);

    const client = std.http.Client.init(allocator);
    defer client.deinit();

    // Request the input from the Advent of Code website
    const request = try client.get(url);
    const response = try request.perform();
    defer response.deinit();

    return try response.readAll(allocator);
}

fn parseInputs(inputs: []const u8) ![]u8 {
    var result = []u8{};

    var lines = std.mem.split(inputs, "\n");
    while (lines.next()) |line| {
        if (line.len > 0) {
            result = std.mem.append(result, line);
            result = std.mem.append(result, "\n");
        }
    }

    return result;
}

pub fn main() !void {
    const allocator = std.heap.page_allocator;

    const input = try fetchAdventOfCodeInput(&allocator, 2023, 1);
    defer allocator.free(input);
    const answer = one(input);

    try std.io.getStdOut().writer().print("Answer: {}\n", .{answer});
}
