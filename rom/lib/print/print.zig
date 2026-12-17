const c = @import("c");
pub const HALIGN_BOTTOM = c.DTEXT_HALIGN_BOTTOM;
pub const HALIGN_TOP = c.DTEXT_HALIGN_TOP;
pub const HALIGN_MIDDLE = c.DTEXT_HALIGN_MIDDLE;
pub const VALIGN_RIGHT = c.DTEXT_VALIGN_RIGHT;
pub const VALIGN_LEFT = c.DTEXT_VALIGN_LEFT;
pub const VALIGN_CENTER = c.DTEXT_VALIGN_CENTER;

const color = @import("../color.zig");
const opt = @import("text_opt.zig");
pub const dtext_opt = opt.dtext_opt;

pub fn dtext(x: u16, y: u16, fg: u16, text: [*:0]const u8) callconv(.c) void {
    opt.dtext_opt(x, y, fg, color.none, HALIGN_TOP, VALIGN_LEFT, text);
}

pub fn dprint_opt(
    x: u16,
    y: u16, // Coordinates of the anchor of the rendered string
    fg: u16,
    bg: u16, // Text color and background color
    halign: u16, // Where x should be relative to the rendered string
    valign: u16, // Where y should be relative to the rendered string
    format: [*:0]const u8, // Printf-like format string to display
    ..., // Potential variadic arguments
) callconv(.c) void {
    _ = x;
    _ = y;
    _ = fg;
    _ = bg;
    _ = halign;
    _ = valign;
    _ = format;
}

pub fn dprint(x: u16, y: u16, fg: u16, format: [*:0]const u8, ...) callconv(.c) void {
    _ = x;
    _ = y;
    _ = fg;
    _ = format;
}

pub fn dtext_size(
    width: [*]c_int, // Rendered width
    height: [*]u16, // Rendered height
    str: [*:0]const u8, // String to display
) callconv(.c) void {
    _ = width;
    _ = height;
    _ = str;
}

pub fn dprint_size(
    width: [*]u16, // Rendered width
    height: [*]u16, // Rendered height
    format: [*:0]const u8, // Printf-like format string to display
    ..., // Potential variadic arguments
) callconv(.c) void {
    _ = width;
    _ = height;
    _ = format;
}
