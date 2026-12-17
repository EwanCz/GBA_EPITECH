const gba = @import("gba");
const c = gba.color;
const p = gba.print;
const s = gba.screen;

extern const __TEXT_SIZE: i32;
extern const __RODATA_SIZE: i32;
extern const __ROM_SIZE: i32;

export fn main(sp: u32, lr: u32) void {
    const rom_size: usize = @intFromPtr(&__ROM_SIZE);
    const code_size: usize = @intFromPtr(&__TEXT_SIZE);
    const const_size: usize = @intFromPtr(&__RODATA_SIZE);
    var y: u16 = 0;
    s.dinit();
    s.dclear(c.red);
    p.dtext_opt(s.SCREEN_X / 2 - 32, 12, c.black, c.none, p.HALIGN_MIDDLE, p.VALIGN_CENTER, "Welcome!");
    y = 3;
    p.dprint(1, (13 * y), c.black, "ROM: %do", rom_size);
    y += 1;
    p.dprint(1, (13 * y), c.black, "Code: %do", code_size);
    y += 1;
    p.dprint(1, (13 * y), c.black, "read-only data: %do", const_size);
    y += 1;
    p.dprint(1, (13 * y), c.black, "stack: %p", sp);
    y += 1;
    p.dprint(1, (13 * y), c.black, "BIOS: %p", lr);
    y += 1;

    return;
}
