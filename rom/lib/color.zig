const c = @import("c");
pub const white: u16 = c.C_WHITE;
pub const light: u16 = c.C_LIGHT;
pub const dark: u16 = c.C_DARK;
pub const black: u16 = c.C_BLACK;
pub const red: u16 = c.C_RED;
pub const green: u16 = c.C_GREEN;
pub const blue: u16 = c.C_BLUE;

// negative in C, so keep the same bits in a u16
pub const none: u16 = @bitCast(@as(i16, c.C_NONE));
pub const invert: u16 = @bitCast(@as(i16, c.C_INVERT));

pub fn rgb(r: u5, g: u5, b: u5) u16 {
    return (@as(u16, b) << 10) | (@as(u16, g) << 5) | r;
}
