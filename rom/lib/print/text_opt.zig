const c = @import("c");
const f = @import("fonts");
const font = f.mono;

const color = @import("../color.zig");
const screen = @import("../screen.zig");

const printErr = error{ InvalidCharacter, HAlignNotExist, VAlignNotExist };

const printState = struct {
    x: i32,
    y: i32,
    fg: u16,
    bg: u16,
};

fn strlen(str: [*:0]const u8) u16 {
    var i: usize = 0;

    while (str[i] != 0) : (i += 1) {}

    return @intCast(i);
}

fn getStringWidth(str: [*:0]const u8) printErr!u16 {
    const len = strlen(str);
    if (!font.proportional) {
        return font.width[0] * len + len;
    }
    var size: usize = 0;
    var i: u32 = 0;
    while (str[i] != 0) : (i += 1) {
        const char = str[i];
        if (char < font.ascii_s or char > font.ascii_e) {
            return printErr.InvalidCharacter;
        }
        size += font.width[char - font.ascii_s];
    }
    return @intCast(size);
}

fn getStartPosition(
    valign: i32,
    halign: i32,
    str: [*:0]const u8,
    state: *printState,
) printErr!void {
    const pixelW = try getStringWidth(str);
    switch (halign) {
        c.DTEXT_HALIGN_BOTTOM => state.x -= font.height,
        c.DTEXT_HALIGN_MIDDLE => state.x -= @divTrunc(font.height, 2),
        c.DTEXT_HALIGN_TOP => {},
        else => return printErr.HAlignNotExist,
    }
    switch (valign) {
        c.DTEXT_VALIGN_LEFT => {},
        c.DTEXT_VALIGN_CENTER => state.y -= @divTrunc(pixelW, 2),
        c.DTEXT_VALIGN_RIGHT => state.y -= pixelW,
        else => return printErr.VAlignNotExist,
    }
}

fn printCharacter(char: []const u8, state: *const printState, width: u8) void {
    // TODO: check if char is on printable y axis and x axis to skip loop
    var y = state.y;

    for (char) |layer| {
        var i: u8 = 0;
        if (y < 0 or y > c.D_HEIGHT) continue;
        while (i < width) : (i += 1) {
            const x = state.x + i;
            if (x >= c.D_WIDTH or x < 0) continue;
            const f_x: u16 = @intCast(x);

            const is_set = (layer >> @intCast(7 - i)) & 1 == 1;
            if (is_set) {
                screen.dpixel(f_x, @intCast(y), state.fg);
            } else {
                if (state.bg != color.none) {
                    screen.dpixel(f_x, @intCast(y), state.bg);
                }
            }
        }
        y += 1;
    }
}

fn getCharWidth(char: u8) u8 {
    if (!font.proportional) {
        return font.width[0];
    }
    return font.width[char - font.ascii_s];
}

pub fn dtext_opt(
    x: u16,
    y: u16,
    fg: u16,
    bg: u16,
    halign: u16,
    valign: u16,
    str: [*:0]const u8,
) callconv(.c) void {
    var state = printState{
        .x = x,
        .y = y,
        .fg = fg,
        .bg = bg,
    };
    getStartPosition(valign, halign, str, &state) catch return;

    var i: u16 = 0;
    var char: u8 = 0;
    while (str[i] != 0) : (i += 1) {
        char = str[i];
        const idx: usize = char - font.ascii_s;
        const start = idx * font.height;
        const end = start + font.height;
        if (start > font.bitmap_size or end > font.bitmap_size) return;
        const width = getCharWidth(char);

        const layers = font.bitmap[start..end];
        printCharacter(layers, &state, width);
        state.x += width + 1;
    }
}
