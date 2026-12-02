const std = @import("std");

const days = .{
    @import("day01.zig"),
    @import("day02.zig"),
    @import("day03.zig"),
    @import("day04.zig"),
    @import("day05.zig"),
    @import("day06.zig"),
    @import("day07.zig"),
    @import("day08.zig"),
    @import("day09.zig"),
    @import("day10.zig"),
    @import("day11.zig"),
    @import("day12.zig"),
};

pub fn main(init: std.process.Init) !void {
    const alloc = init.arena.allocator();

    const args = try init.minimal.args.toSlice(alloc);
    if (args.len < 2) {
        std.debug.print("usage: zig run main.zig -- <day>\n", .{});
        return;
    }
    const day = try std.fmt.parseInt(usize, args[1], 10);

    var buf: [32]u8 = undefined;
    const path = try std.fmt.bufPrint(&buf, "../inputs/{d:0>2}.txt", .{day});
    const input = try std.Io.Dir.cwd().readFileAlloc(init.io, path, alloc, .unlimited);

    inline for (days, 1..) |d, n| {
        if (n == day) {
            std.debug.print("part 1: {}\n", .{try d.part1(alloc, input)});
            std.debug.print("part 2: {}\n", .{try d.part2(alloc, input)});
        }
    }
}
