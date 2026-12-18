const c = @import("c");

pub const font_type = c.gba_font_t;

extern const font_mono: c.gba_font_t;
pub const mono = &font_mono;
extern const font_prop: c.gba_font_t;
pub const prop = &font_prop;
