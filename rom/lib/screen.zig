const c = @import("c");
pub const SCREEN_X: u16 = c.D_WIDTH;
pub const SCREEN_Y: u16 = c.D_HEIGHT;

const SCREEN_PTR: [*]u16 = @ptrCast(c.HW_VRAM_ADDR);

const Position = struct {
    x: u16,
    y: u16,
};

const SCREEN_ERROR = error{};

fn in_screen(x: usize, y: usize) *u16 {
    const pos: usize = y * SCREEN_X + x;

    return &SCREEN_PTR[pos];
}

pub fn dinit() callconv(.c) void {
    const DISPCNT: *volatile u16 = @ptrFromInt(0x04000000); // LCD Display Control

    // configure the LCD
    // - select mode 3 : full screen Video RAM
    // - select background 2 : required by the mode 3
    DISPCNT.* = 0x0403;
}

pub fn dclear(color: u16) callconv(.c) void {
    for (0..(SCREEN_X * SCREEN_Y)) |i| {
        SCREEN_PTR[i] = color;
    }
}

pub fn drect(x1: u16, y1: u16, x2: u16, y2: u16, color: u16) callconv(.c) void {
    if (x1 > x2 or y1 > y2 or y2 > SCREEN_Y or x2 > SCREEN_X)
        return;

    for (x1..x2 + 1) |x| {
        for (y1..y2 + 1) |y| {
            in_screen(x, y).* = color;
        }
    }
}

pub fn dpixel(x: u16, y: u16, color: u16) callconv(.c) void {
    in_screen(x, y).* = color;
}

pub fn dgetpixel(x: u16, y: u16) callconv(.c) u16 {
    return in_screen(x, y).*;
}
