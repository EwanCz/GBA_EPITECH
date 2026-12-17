const std = @import("std");

pub const FmtError = error{ BufferFull, InvalidFlag };

pub const buffer_size: u16 = 127;

const Out = struct {
    buffer: *[buffer_size:0]u8,
    len: u16 = 0,

    fn putChar(self: *Out, char: u8) FmtError!void {
        if (self.len >= buffer_size) return FmtError.BufferFull;
        self.buffer[self.len] = char;
        self.len += 1;
    }

    fn putUnsigned(self: *Out, value: u32, base: u32) FmtError!void {
        const digits = "0123456789abcdef";
        var tmp: [32]u8 = undefined;
        var n: usize = 0;
        var v = value;

        while (true) {
            tmp[n] = digits[v % base];
            n += 1;
            v /= base;
            if (v == 0) break;
        }
        while (n > 0) {
            n -= 1;
            try self.putChar(tmp[n]);
        }
    }

    fn putInt(self: *Out, value: i32) FmtError!void {
        var magnitude: u32 = @bitCast(value);
        if (value < 0) {
            try self.putChar('-');
            magnitude = 0 -% magnitude;
        }
        try self.putUnsigned(magnitude, 10);
    }

    fn putPointer(self: *Out, addr: usize) FmtError!void {
        try self.putChar('0');
        try self.putChar('x');
        try self.putUnsigned(@intCast(addr), 16);
    }
};

fn makeFlag(flag: u8, out: *Out, list: *std.builtin.VaList) FmtError!void {
    switch (flag) {
        'd' => try out.putInt(@cVaArg(list, i32)),
        'x' => try out.putUnsigned(@cVaArg(list, u32), 16),
        'p' => try out.putPointer(@cVaArg(list, usize)),
        else => return FmtError.InvalidFlag,
    }
}

fn isFlag(char: u8) bool {
    const flags = "dxp";
    for (flags) |flag| {
        if (char == flag) return true;
    }
    return false;
}

pub fn fmt(list: *std.builtin.VaList, format: [*:0]const u8, buffer: *[buffer_size:0]u8) FmtError!void {
    var out = Out{ .buffer = buffer };
    var i: usize = 0;

    buffer[0] = 0;
    defer buffer[out.len] = 0;

    while (format[i] != 0) {
        if (format[i] == '%' and isFlag(format[i + 1])) {
            try makeFlag(format[i + 1], &out, list);
            i += 2;
            continue;
        }
        try out.putChar(format[i]);
        i += 1;
    }
}
