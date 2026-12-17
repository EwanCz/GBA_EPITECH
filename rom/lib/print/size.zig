const f = @import("fonts");

const sizeErr = error{CharIsOutOfScope};

fn strlen(str: [*:0]const u8) u16 {
    var i: usize = 0;

    while (str[i] != 0) : (i += 1) {}

    return @intCast(i);
}

pub fn getStringWidth(str: [*:0]const u8, font: *const f.font_type) sizeErr!u16 {
    const len = strlen(str);
    if (!font.proportional) {
        return font.width[0] * len + len;
    }
    var size: usize = 0;
    var i: u32 = 0;
    while (str[i] != 0) : (i += 1) {
        const char = str[i];
        if (char < font.ascii_s or char > font.ascii_e) {
            return sizeErr.CharIsOutOfScope;
        }
        size += font.width[char - font.ascii_s];
    }
    return @intCast(size);
}
