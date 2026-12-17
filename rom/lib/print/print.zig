const c = @import("c");
pub const HALIGN_BOTTOM = c.DTEXT_HALIGN_BOTTOM;
pub const HALIGN_TOP = c.DTEXT_HALIGN_TOP;
pub const HALIGN_MIDDLE = c.DTEXT_HALIGN_MIDDLE;
pub const VALIGN_RIGHT = c.DTEXT_VALIGN_RIGHT;
pub const VALIGN_LEFT = c.DTEXT_VALIGN_LEFT;
pub const VALIGN_CENTER = c.DTEXT_VALIGN_CENTER;

const color = @import("../color.zig");
pub const dtext_opt = @import("text_opt.zig").dtext_opt;
const fmt = @import("format.zig");
const getWidth = @import("size.zig").getStringWidth;

pub fn dtext(x: u16, y: u16, fg: u16, text: [*:0]const u8) callconv(.c) void {
    dtext_opt(x, y, fg, color.none, HALIGN_TOP, VALIGN_LEFT, text);
}

pub fn dprint_opt(
    x: u16,
    y: u16,
    fg: u16,
    bg: u16,
    halign: u16,
    valign: u16,
    format: [*:0]const u8,
    ...,
) callconv(.c) void {
    var buffer: [fmt.buffer_size:0]u8 = undefined;
    var list = @cVaStart();
    defer @cVaEnd(&list);

    fmt.fmt(&list, format, &buffer) catch return;

    dtext_opt(
        x,
        y,
        fg,
        bg,
        halign,
        valign,
        buffer[0..],
    );
}

pub fn dprint(x: u16, y: u16, fg: u16, format: [*:0]const u8, ...) callconv(.c) void {
    var buffer: [fmt.buffer_size:0]u8 = undefined;
    var list = @cVaStart();
    defer @cVaEnd(&list);

    fmt.fmt(&list, format, &buffer) catch return;

    dtext_opt(
        x,
        y,
        fg,
        color.none,
        HALIGN_TOP,
        VALIGN_LEFT,
        buffer[0..],
    );
}

pub fn dtext_size(
    width: [*]u16,
    height: [*]u16,
    str: [*:0]const u8,
) callconv(.c) void {
    const f = @import("fonts").mono;

    width[0] = getWidth(str, f) catch return;
    height[0] = f.height;
}

pub fn dprint_size(
    width: [*]u16,
    height: [*]u16,
    format: [*:0]const u8,
    ...,
) callconv(.c) void {
    var buffer: [fmt.buffer_size:0]u8 = undefined;
    var list = @cVaStart();
    defer @cVaEnd(&list);

    fmt.fmt(&list, format, &buffer) catch return;
    const f = @import("fonts").mono;

    width[0] = getWidth(buffer[0..], f) catch return;
    height[0] = f.height;
}
